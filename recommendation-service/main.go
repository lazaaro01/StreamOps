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

type Recommendation struct {
	MovieID     string  `json:"movieId"`
	Title       string  `json:"title"`
	Score       float64 `json:"score"`
	Reason      string  `json:"reason"`
}

type Service struct {
	mu            sync.RWMutex
	state         ServiceState
	startTime     time.Time
	simulateDelay time.Duration
	hasError      bool
	eventURL      string
}

func (s *Service) getInfo() ServiceInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return ServiceInfo{
		Name:      "recommendation-service",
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
			"service": "recommendation-service",
			"details": details,
		}
		data, _ := json.Marshal(body)
		http.Post(s.eventURL+"/events", "application/json", bytes.NewReader(data))
	}()
}

var allMovies = []struct {
	ID    string
	Title string
	Genre string
}{
	{"1", "Inception", "Sci-Fi"},
	{"2", "The Matrix", "Sci-Fi"},
	{"3", "Interstellar", "Sci-Fi"},
	{"4", "Parasite", "Drama"},
	{"5", "The Dark Knight", "Action"},
	{"6", "Pulp Fiction", "Crime"},
	{"7", "Fight Club", "Drama"},
	{"8", "Forrest Gump", "Drama"},
	{"9", "The Lord of the Rings", "Fantasy"},
	{"10", "Spirited Away", "Animation"},
	{"11", "Gladiator", "Action"},
	{"12", "The Shawshank Redemption", "Drama"},
	{"13", "Breaking Bad", "Crime"},
	{"14", "Stranger Things", "Sci-Fi"},
	{"15", "Coco", "Animation"},
}

var reasons = []string{
	"Based on your viewing history",
	"Trending in your region",
	"Similar to movies you liked",
	"Top rated this month",
	"Because you watched similar genres",
	"Critically acclaimed",
	"Fan favorite",
}

func generateRecommendations(userID string) []Recommendation {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	count := rng.Intn(4) + 3
	indices := rng.Perm(len(allMovies))
	recs := make([]Recommendation, 0, count)

	for i := 0; i < count && i < len(indices); i++ {
		movie := allMovies[indices[i]]
		recs = append(recs, Recommendation{
			MovieID: movie.ID,
			Title:   movie.Title,
			Score:   float64(rng.Intn(40)+60) + rng.Float64(),
			Reason:  reasons[rng.Intn(len(reasons))],
		})
	}
	return recs
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	svc := &Service{
		state:     StateOnline,
		startTime: time.Now(),
		eventURL:  os.Getenv("EVENT_SERVICE_URL"),
	}

	app := fiber.New(fiber.Config{
		AppName: "recommendation-service",
	})

	app.Use(cors.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(svc.getInfo())
	})

	app.Get("/recommendations/:userId", func(c *fiber.Ctx) error {
		svc.mu.RLock()
		state := svc.state
		hasError := svc.hasError
		delay := svc.simulateDelay
		svc.mu.RUnlock()

		if state == StateOffline {
			return c.Status(503).JSON(fiber.Map{"error": "Service unavailable"})
		}
		if hasError {
			return c.Status(500).JSON(fiber.Map{"error": "Simulated error"})
		}
		if delay > 0 {
			time.Sleep(delay)
		}

		userID := c.Params("userId")
		recs := generateRecommendations(userID)
		return c.JSON(fiber.Map{
			"userId":         userID,
			"recommendations": recs,
		})
	})

	app.Get("/metrics", func(c *fiber.Ctx) error {
		info := svc.getInfo()
		return c.JSON(fiber.Map{
			"service": info.Name,
			"status":  info.Status,
			"uptime":  info.Uptime,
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

	log.Printf("Recommendation service starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
