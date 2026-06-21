package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type Event struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	Service   string          `json:"service"`
	Timestamp time.Time       `json:"timestamp"`
	Details   json.RawMessage `json:"details"`
}

type RecoveryAction struct {
	ID            string    `json:"id"`
	Service       string    `json:"service"`
	StartedAt     time.Time `json:"startedAt"`
	CompletedAt   time.Time `json:"completedAt,omitempty"`
	Status        string    `json:"status"`
	RecoveryDelay int       `json:"recoveryDelay"`
}

type Service struct {
	mu            sync.RWMutex
	state         ServiceState
	startTime     time.Time
	eventURL      string
	serviceURLs   map[string]string
	recoveryDelay time.Duration
	recoveryLog   []RecoveryAction
	lastEventID   string
	activeRecoveries map[string]bool
}

type ServiceState string

const (
	StateOnline     ServiceState = "ONLINE"
	StateOffline    ServiceState = "OFFLINE"
	StateRecovering ServiceState = "RECOVERING"
	StateDegraded   ServiceState = "DEGRADED"
)

func NewService(eventURL string, recoveryDelay int) *Service {
	return &Service{
		state:            StateOnline,
		startTime:        time.Now(),
		eventURL:         eventURL,
		serviceURLs:      make(map[string]string),
		recoveryDelay:    time.Duration(recoveryDelay) * time.Second,
		recoveryLog:      make([]RecoveryAction, 0),
		activeRecoveries: make(map[string]bool),
	}
}

func (s *Service) postEvent(eventType, service, details string) {
	if s.eventURL == "" {
		return
	}
	go func() {
		body := map[string]string{
			"type":    eventType,
			"service": service,
			"details": details,
		}
		data, _ := json.Marshal(body)
		http.Post(s.eventURL+"/events", "application/json", bytes.NewReader(data))
	}()
}

func (s *Service) recoverService(serviceName string) {
	s.mu.Lock()
	if s.activeRecoveries[serviceName] {
		s.mu.Unlock()
		return
	}
	s.activeRecoveries[serviceName] = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.activeRecoveries, serviceName)
		s.mu.Unlock()
	}()

	url, ok := s.serviceURLs[serviceName]
	if !ok {
		log.Printf("[RECOVERY] No URL configured for %s", serviceName)
		return
	}

	action := RecoveryAction{
		ID:            fmt.Sprintf("rec-%d", time.Now().UnixNano()),
		Service:       serviceName,
		StartedAt:     time.Now(),
		Status:        "recovering",
		RecoveryDelay: int(s.recoveryDelay.Seconds()),
	}

	s.mu.Lock()
	s.recoveryLog = append(s.recoveryLog, action)
	s.mu.Unlock()

	log.Printf("[RECOVERY] Starting recovery for %s (delay: %v)", serviceName, s.recoveryDelay)
	s.postEvent("SERVICE_RECOVERING", serviceName, "Recovery process started")

	time.Sleep(s.recoveryDelay)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(url+"/__recover", "application/json", nil)
	if err != nil {
		log.Printf("[RECOVERY] Failed to recover %s: %v", serviceName, err)
		action.Status = "failed"
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		action.Status = "recovered"
		action.CompletedAt = time.Now()
		log.Printf("[RECOVERY] Successfully recovered %s", serviceName)
		s.postEvent("SERVICE_RECOVERED", serviceName, "Service successfully recovered")
	} else {
		body, _ := io.ReadAll(resp.Body)
		action.Status = "failed"
		log.Printf("[RECOVERY] Recovery of %s returned status %d: %s", serviceName, resp.StatusCode, string(body))
	}

	s.mu.Lock()
	for i, a := range s.recoveryLog {
		if a.ID == action.ID {
			s.recoveryLog[i] = action
			break
		}
	}
	s.mu.Unlock()
}

func (s *Service) pollEvents() {
	if s.eventURL == "" {
		return
	}

	ticker := time.NewTicker(3 * time.Second)
	for range ticker.C {
		url := s.eventURL + "/events?type=SERVICE_DOWN&limit=10"
		resp, err := http.Get(url)
		if err != nil {
			continue
		}

		var events []Event
		if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
			resp.Body.Close()
			continue
		}
		resp.Body.Close()

		for _, event := range events {
			if event.Service == "recovery-service" || event.Service == "api-gateway" {
				continue
			}
			go s.recoverService(event.Service)
		}
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8086"
	}

	eventURL := os.Getenv("EVENT_SERVICE_URL")
	delayStr := os.Getenv("RECOVERY_DELAY")
	delay := 3
	if delayStr != "" {
		fmt.Sscanf(delayStr, "%d", &delay)
	}

	svc := NewService(eventURL, delay)

	svc.serviceURLs["catalog-service"] = getEnvOrDefault("CATALOG_URL", "http://localhost:8081")
	svc.serviceURLs["stream-service"] = getEnvOrDefault("STREAM_URL", "http://localhost:8082")
	svc.serviceURLs["recommendation-service"] = getEnvOrDefault("RECOMMENDATION_URL", "http://localhost:8083")

	go svc.pollEvents()

	app := fiber.New(fiber.Config{
		AppName: "recovery-service",
	})

	app.Use(cors.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"name":      "recovery-service",
			"status":    StateOnline,
			"uptime":    int64(time.Since(svc.startTime).Seconds()),
			"lastCheck": time.Now(),
		})
	})

	app.Get("/log", func(c *fiber.Ctx) error {
		svc.mu.RLock()
		defer svc.mu.RUnlock()
		return c.JSON(svc.recoveryLog)
	})

	app.Get("/metrics", func(c *fiber.Ctx) error {
		svc.mu.RLock()
		defer svc.mu.RUnlock()
		successCount := 0
		failCount := 0
		for _, a := range svc.recoveryLog {
			if a.Status == "recovered" {
				successCount++
			} else if a.Status == "failed" {
				failCount++
			}
		}
		return c.JSON(fiber.Map{
			"service":        "recovery-service",
			"status":         svc.state,
			"recoveryDelay":  int(svc.recoveryDelay.Seconds()),
			"totalRecoveries": len(svc.recoveryLog),
			"successCount":   successCount,
			"failCount":      failCount,
		})
	})

	app.Post("/__toggle", func(c *fiber.Ctx) error {
		svc.mu.Lock()
		if svc.state == StateOffline {
			svc.state = StateOnline
		} else {
			svc.state = StateOffline
		}
		svc.mu.Unlock()
		return c.JSON(fiber.Map{
			"name":   "recovery-service",
			"status": svc.state,
		})
	})

	app.Post("/__settings/recovery-delay", func(c *fiber.Ctx) error {
		var req struct {
			Delay int `json:"delay"`
		}
		if err := c.BodyParser(&req); err != nil || req.Delay < 1 {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid delay"})
		}
		svc.mu.Lock()
		svc.recoveryDelay = time.Duration(req.Delay) * time.Second
		svc.mu.Unlock()
		return c.JSON(fiber.Map{"recoveryDelay": req.Delay})
	})

	log.Printf("Recovery service starting on port %s (delay: %ds)", port, delay)
	log.Fatal(app.Listen(":" + port))
}

func getEnvOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
