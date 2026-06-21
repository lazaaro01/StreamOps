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

type ServiceState string

const (
	StateOnline     ServiceState = "ONLINE"
	StateOffline    ServiceState = "OFFLINE"
	StateRecovering ServiceState = "RECOVERING"
	StateDegraded   ServiceState = "DEGRADED"
)

type ServiceHealth struct {
	Name      string       `json:"name"`
	Status    ServiceState `json:"status"`
	Uptime    int64        `json:"uptime"`
	LastCheck time.Time    `json:"lastCheck"`
	Latency   int64        `json:"latency"`
	Error     string       `json:"error,omitempty"`
}

type ServiceTarget struct {
	Name string
	URL  string
}

type Checker struct {
	mu             sync.RWMutex
	services       map[string]*ServiceHealth
	targets        []ServiceTarget
	eventURL       string
	totalChecks    int64
	failedChecks   int64
	checkInterval  time.Duration
	previousStates map[string]ServiceState
}

func NewChecker(targets []ServiceTarget, eventURL string, intervalSeconds int) *Checker {
	c := &Checker{
		services:       make(map[string]*ServiceHealth),
		targets:        targets,
		eventURL:       eventURL,
		checkInterval:  time.Duration(intervalSeconds) * time.Second,
		previousStates: make(map[string]ServiceState),
	}
	for _, t := range targets {
		c.services[t.Name] = &ServiceHealth{
			Name:      t.Name,
			Status:    StateOnline,
			LastCheck: time.Now(),
		}
		c.previousStates[t.Name] = StateOnline
	}
	return c
}

func (c *Checker) postEvent(eventType, service, details string) {
	if c.eventURL == "" {
		return
	}
	go func() {
		body := map[string]string{
			"type":    eventType,
			"service": service,
			"details": details,
		}
		data, _ := json.Marshal(body)
		http.Post(c.eventURL+"/events", "application/json", bytes.NewReader(data))
	}()
}

func (c *Checker) checkService(target ServiceTarget) {
	start := time.Now()
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(target.URL + "/health")

	latency := time.Since(start).Milliseconds()

	c.mu.Lock()
	defer c.mu.Unlock()

	c.totalChecks++
	health := c.services[target.Name]
	health.LastCheck = time.Now()
	health.Latency = latency

	prevState := c.previousStates[target.Name]

	if err != nil || resp == nil || resp.StatusCode != 200 {
		health.Error = fmt.Sprintf("Health check failed: %v", err)
		if resp != nil {
			bodyBytes, _ := io.ReadAll(resp.Body)
			health.Error = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(bodyBytes))
			resp.Body.Close()
		}

		c.failedChecks++

		if prevState == StateOnline || prevState == "" {
			health.Status = StateDegraded
			c.previousStates[target.Name] = StateDegraded
			log.Printf("[MONITOR] %s degraded: %s", target.Name, health.Error)
		}

		if c.failedChecks%2 == 0 && prevState != StateOffline {
			health.Status = StateOffline
			c.previousStates[target.Name] = StateOffline
			log.Printf("[MONITOR] %s is OFFLINE", target.Name)
			c.postEvent("SERVICE_DOWN", target.Name, fmt.Sprintf("Health check failed after multiple attempts: %s", health.Error))
		}
		return
	}

	if resp != nil {
		bodyBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		_ = bodyBytes
	}

	health.Error = ""

	if prevState == StateOffline || prevState == StateDegraded {
		health.Status = StateOnline
		c.previousStates[target.Name] = StateOnline
		log.Printf("[MONITOR] %s is back ONLINE", target.Name)
		c.postEvent("SERVICE_UP", target.Name, "Service is healthy again")
	} else {
		health.Status = StateOnline
		c.previousStates[target.Name] = StateOnline
	}
}

func (c *Checker) start() {
	ticker := time.NewTicker(c.checkInterval)
	go func() {
		for range ticker.C {
			for _, target := range c.targets {
				c.checkService(target)
			}
		}
	}()
}

func (c *Checker) getStatus() []ServiceHealth {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]ServiceHealth, 0, len(c.services))
	for _, s := range c.services {
		result = append(result, *s)
	}
	return result
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
	}

	eventURL := os.Getenv("EVENT_SERVICE_URL")
	intervalStr := os.Getenv("CHECK_INTERVAL")
	interval := 5
	if intervalStr != "" {
		fmt.Sscanf(intervalStr, "%d", &interval)
	}

	targets := []ServiceTarget{
		{Name: "catalog-service", URL: getEnvOrDefault("CATALOG_URL", "http://localhost:8081")},
		{Name: "stream-service", URL: getEnvOrDefault("STREAM_URL", "http://localhost:8082")},
		{Name: "recommendation-service", URL: getEnvOrDefault("RECOMMENDATION_URL", "http://localhost:8083")},
		{Name: "event-service", URL: getEnvOrDefault("EVENT_URL", "http://localhost:8084")},
		{Name: "recovery-service", URL: getEnvOrDefault("RECOVERY_URL", "http://localhost:8086")},
		{Name: "api-gateway", URL: getEnvOrDefault("GATEWAY_URL", "http://localhost:8080")},
	}

	checker := NewChecker(targets, eventURL, interval)
	checker.start()

	app := fiber.New(fiber.Config{
		AppName: "monitoring-service",
	})

	app.Use(cors.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "ONLINE",
			"service":   "monitoring-service",
			"uptime":    int64(time.Since(time.Now()).Seconds()),
			"lastCheck": time.Now(),
		})
	})

	app.Get("/status", func(c *fiber.Ctx) error {
		statuses := checker.getStatus()
		return c.JSON(statuses)
	})

	app.Get("/metrics", func(c *fiber.Ctx) error {
		checker.mu.RLock()
		defer checker.mu.RUnlock()
		onlineCount := 0
		offlineCount := 0
		degradedCount := 0
		for _, s := range checker.services {
			switch s.Status {
			case StateOnline:
				onlineCount++
			case StateOffline:
				offlineCount++
			default:
				degradedCount++
			}
		}
		return c.JSON(fiber.Map{
			"totalChecks":  checker.totalChecks,
			"failedChecks": checker.failedChecks,
			"servicesOnline":  onlineCount,
			"servicesOffline": offlineCount,
			"servicesDegraded": degradedCount,
		})
	})

	log.Printf("Monitoring service starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func getEnvOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
