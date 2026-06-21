package main

import (
	"bytes"
	"encoding/json"
	"fmt"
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

type ServiceInfo struct {
	Name      string       `json:"name"`
	Status    ServiceState `json:"status"`
	Uptime    int64        `json:"uptime"`
	LastCheck time.Time    `json:"lastCheck"`
}

type Movie struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Genre       string  `json:"genre"`
	Year        int     `json:"year"`
	Description string  `json:"description"`
	PosterURL   string  `json:"posterUrl"`
	Rating      float64 `json:"rating"`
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
		Name:      "catalog-service",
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
			"service": "catalog-service",
			"details": details,
		}
		data, _ := json.Marshal(body)
		http.Post(s.eventURL+"/events", "application/json", bytes.NewReader(data))
	}()
}

var movies []Movie

func initMovies() {
	movies = []Movie{
		{ID: "1", Title: "Inception", Genre: "Sci-Fi", Year: 2010, Description: "A thief who steals corporate secrets through dream-sharing technology.", Rating: 8.8, PosterURL: "/posters/inception.jpg"},
		{ID: "2", Title: "The Matrix", Genre: "Sci-Fi", Year: 1999, Description: "A computer hacker learns about the true nature of reality.", Rating: 8.7, PosterURL: "/posters/matrix.jpg"},
		{ID: "3", Title: "Interstellar", Genre: "Sci-Fi", Year: 2014, Description: "A team of explorers travel through a wormhole in space.", Rating: 8.7, PosterURL: "/posters/interstellar.jpg"},
		{ID: "4", Title: "Parasite", Genre: "Drama", Year: 2019, Description: "Greed and class discrimination threaten the newly formed symbiotic relationship.", Rating: 8.5, PosterURL: "/posters/parasite.jpg"},
		{ID: "5", Title: "The Dark Knight", Genre: "Action", Year: 2008, Description: "When the menace known as the Joker wreaks havoc on Gotham.", Rating: 9.0, PosterURL: "/posters/dark-knight.jpg"},
		{ID: "6", Title: "Pulp Fiction", Genre: "Crime", Year: 1994, Description: "The lives of two mob hitmen, a boxer, and a pair of diner bandits.", Rating: 8.9, PosterURL: "/posters/pulp-fiction.jpg"},
		{ID: "7", Title: "Fight Club", Genre: "Drama", Year: 1999, Description: "An insomniac office worker and a devil-may-care soap maker form an underground fight club.", Rating: 8.8, PosterURL: "/posters/fight-club.jpg"},
		{ID: "8", Title: "Forrest Gump", Genre: "Drama", Year: 1994, Description: "The presidencies of Kennedy and Johnson through the eyes of an Alabama man.", Rating: 8.8, PosterURL: "/posters/forrest-gump.jpg"},
		{ID: "9", Title: "The Lord of the Rings", Genre: "Fantasy", Year: 2001, Description: "A meek Hobbit and eight companions set out on a journey to destroy the One Ring.", Rating: 8.8, PosterURL: "/posters/lotr.jpg"},
		{ID: "10", Title: "Spirited Away", Genre: "Animation", Year: 2001, Description: "During her family's move to the suburbs, a sullen 10-year-old girl wanders into a world ruled by gods, witches, and spirits.", Rating: 8.6, PosterURL: "/posters/spirited-away.jpg"},
		{ID: "11", Title: "Gladiator", Genre: "Action", Year: 2000, Description: "A former Roman General sets out to exact vengeance against the corrupt emperor who murdered his family.", Rating: 8.5, PosterURL: "/posters/gladiator.jpg"},
		{ID: "12", Title: "The Shawshank Redemption", Genre: "Drama", Year: 1994, Description: "Two imprisoned men bond over a number of years, finding solace and eventual redemption.", Rating: 9.3, PosterURL: "/posters/shawshank.jpg"},
		{ID: "13", Title: "Breaking Bad", Genre: "Crime", Year: 2008, Description: "A high school chemistry teacher diagnosed with inoperable lung cancer turns to manufacturing and selling methamphetamine.", Rating: 9.5, PosterURL: "/posters/breaking-bad.jpg"},
		{ID: "14", Title: "Stranger Things", Genre: "Sci-Fi", Year: 2016, Description: "When a young boy disappears, his mother, a police chief, and his friends must confront terrifying supernatural forces.", Rating: 8.7, PosterURL: "/posters/stranger-things.jpg"},
		{ID: "15", Title: "Coco", Genre: "Animation", Year: 2017, Description: "Aspiring musician Miguel enters the Land of the Dead to find his great-great-grandfather.", Rating: 8.4, PosterURL: "/posters/coco.jpg"},
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	svc := &Service{
		state:     StateOnline,
		startTime: time.Now(),
		eventURL:  os.Getenv("EVENT_SERVICE_URL"),
	}

	initMovies()

	app := fiber.New(fiber.Config{
		AppName: "catalog-service",
	})

	app.Use(cors.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		info := svc.getInfo()
		return c.JSON(info)
	})

	app.Get("/movies", func(c *fiber.Ctx) error {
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

		genre := c.Query("genre")
		if genre != "" {
			var filtered []Movie
			for _, m := range movies {
				if m.Genre == genre {
					filtered = append(filtered, m)
				}
			}
			return c.JSON(filtered)
		}
		return c.JSON(movies)
	})

	app.Get("/movies/:id", func(c *fiber.Ctx) error {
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

		id := c.Params("id")
		for _, m := range movies {
			if m.ID == id {
				return c.JSON(m)
			}
		}
		return c.Status(404).JSON(fiber.Map{"error": "Movie not found"})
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

	app.Get("/metrics", func(c *fiber.Ctx) error {
		info := svc.getInfo()
		return c.JSON(fiber.Map{
			"service": info.Name,
			"status":  info.Status,
			"uptime":  info.Uptime,
			"movies":  len(movies),
		})
	})

	log.Printf("Catalog service starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
