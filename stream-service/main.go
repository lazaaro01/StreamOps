package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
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

type ServiceInfo struct {
	Name      string       `json:"name"`
	Status    ServiceState `json:"status"`
	Uptime    int64        `json:"uptime"`
	LastCheck time.Time    `json:"lastCheck"`
}

type StreamProgress struct {
	MovieID    string  `json:"movieId"`
	Progress   float64 `json:"progress"`
	Bitrate    int     `json:"bitrate"`
	Buffering  bool    `json:"buffering"`
	Quality    string  `json:"quality"`
}

type Service struct {
	mu            sync.RWMutex
	state         ServiceState
	startTime     time.Time
	simulateDelay time.Duration
	hasError      bool
	eventURL      string
	totalStreams  int64
	failedStreams int64
}

func (s *Service) getInfo() ServiceInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return ServiceInfo{
		Name:      "stream-service",
		Status:    s.state,
		Uptime:    int64(time.Since(s.startTime).Seconds()),
		LastCheck: time.Now(),
	}
}

func (s *Service) toggle() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == StateOffline {
		s.state = StateOnline
		s.postEvent("SERVICE_UP", "Service toggled online")
	} else {
		s.state = StateOffline
		s.postEvent("SERVICE_DOWN", "Service toggled offline by operator")
	}
}

func (s *Service) recover() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == StateOffline || s.state == StateRecovering {
		s.state = StateOnline
		s.postEvent("SERVICE_RECOVERED", "Service automatically recovered")
	}
}

func (s *Service) simulateLatency(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = StateDegraded
	s.simulateDelay = d
	s.postEvent("LATENCY_SIMULATION", fmt.Sprintf("Latency of %v simulated", d))
}

func (s *Service) simulateError() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = StateDegraded
	s.hasError = true
	s.postEvent("ERROR_SIMULATION", "Error state simulated")
}

func (s *Service) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = StateOnline
	s.simulateDelay = 0
	s.hasError = false
	s.postEvent("SERVICE_RESTARTED", "Service reset to normal")
}

func (s *Service) postEvent(eventType, details string) {
	if s.eventURL == "" {
		return
	}
	go func() {
		body := map[string]string{
			"type":    eventType,
			"service": "stream-service",
			"details": details,
		}
		data, _ := json.Marshal(body)
		http.Post(s.eventURL+"/events", "application/json", bytes.NewReader(data))
	}()
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	svc := &Service{
		state:     StateOnline,
		startTime: time.Now(),
		eventURL:  os.Getenv("EVENT_SERVICE_URL"),
	}

	app := fiber.New(fiber.Config{
		AppName: "stream-service",
	})

	app.Use(cors.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(svc.getInfo())
	})

	app.Get("/stream/:movieId", func(c *fiber.Ctx) error {
		svc.mu.RLock()
		state := svc.state
		hasError := svc.hasError
		delay := svc.simulateDelay
		svc.mu.RUnlock()

		if state == StateOffline {
			return c.Status(503).JSON(fiber.Map{"error": "Service unavailable"})
		}
		if hasError {
			svc.mu.Lock()
			svc.failedStreams++
			svc.mu.Unlock()
			return c.Status(500).JSON(fiber.Map{"error": "Simulated stream error"})
		}
		if delay > 0 {
			time.Sleep(delay)
		}

		movieID := c.Params("movieId")
		svc.mu.Lock()
		svc.totalStreams++
		svc.mu.Unlock()

		qualities := []string{"720p", "1080p", "4K"}
		progress := StreamProgress{
			MovieID:   movieID,
			Progress:  rand.Float64() * 100,
			Bitrate:   rand.Intn(15000) + 2000,
			Buffering: rand.Float64() < 0.1,
			Quality:   qualities[rand.Intn(len(qualities))],
		}

		return c.JSON(progress)
	})

	app.Get("/metrics", func(c *fiber.Ctx) error {
		svc.mu.RLock()
		defer svc.mu.RUnlock()
		availability := 100.0
		if svc.totalStreams > 0 {
			availability = float64(svc.totalStreams-svc.failedStreams) / float64(svc.totalStreams) * 100
		}
		return c.JSON(fiber.Map{
			"service":        "stream-service",
			"status":         svc.state,
			"uptime":         int64(time.Since(svc.startTime).Seconds()),
			"totalStreams":   svc.totalStreams,
			"failedStreams":  svc.failedStreams,
			"availability":   fmt.Sprintf("%.2f%%", availability),
		})
	})

	app.Post("/__toggle", func(c *fiber.Ctx) error {
		svc.toggle()
		return c.JSON(svc.getInfo())
	})

	app.Post("/__recover", func(c *fiber.Ctx) error {
		svc.recover()
		return c.JSON(svc.getInfo())
	})

	app.Post("/__simulate/latency", func(c *fiber.Ctx) error {
		delay := c.QueryInt("ms", 2000)
		svc.simulateLatency(time.Duration(delay) * time.Millisecond)
		return c.JSON(svc.getInfo())
	})

	app.Post("/__simulate/error", func(c *fiber.Ctx) error {
		svc.simulateError()
		return c.JSON(svc.getInfo())
	})

	app.Post("/__simulate/reset", func(c *fiber.Ctx) error {
		svc.reset()
		return c.JSON(svc.getInfo())
	})

	log.Printf("Stream service starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
