package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type Event struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	Service   string          `json:"service"`
	Timestamp time.Time       `json:"timestamp"`
	Details   json.RawMessage `json:"details"`
}

type CreateEventRequest struct {
	Type      string `json:"type"`
	Service   string `json:"service"`
	Timestamp string `json:"timestamp"`
	Details   string `json:"details"`
}

type EventStore interface {
	Insert(e Event) error
	List(eventType, service string, limit, offset int) ([]Event, error)
	GetByID(id string) (Event, error)
	Stats() (map[string]int, int, error)
}

type PostgresStore struct {
	db  *sql.DB
	rdb *redis.Client
	ctx context.Context
}

func NewPostgresStore() (*PostgresStore, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "streamops")
	password := getEnv("DB_PASSWORD", "streamops123")
	dbname := getEnv("DB_NAME", "streamops")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err = db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	query := `
	CREATE TABLE IF NOT EXISTS events (
		id UUID PRIMARY KEY,
		type VARCHAR(50) NOT NULL,
		service VARCHAR(100) NOT NULL,
		timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		details JSONB
	);
	CREATE INDEX IF NOT EXISTS idx_events_timestamp ON events(timestamp DESC);
	CREATE INDEX IF NOT EXISTS idx_events_type ON events(type);
	CREATE INDEX IF NOT EXISTS idx_events_service ON events(service);
	`
	if _, err := db.Exec(query); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	ctx := context.Background()
	var rdb *redis.Client
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}
	rdb = redis.NewClient(&redis.Options{Addr: redisURL})
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		log.Printf("Redis not available (%v), continuing without cache", err)
		rdb = nil
	} else {
		log.Println("Redis connected")
	}

	return &PostgresStore{db: db, rdb: rdb, ctx: ctx}, nil
}

func (s *PostgresStore) Insert(e Event) error {
	_, err := s.db.Exec(
		"INSERT INTO events (id, type, service, timestamp, details) VALUES ($1, $2, $3, $4, $5)",
		e.ID, e.Type, e.Service, e.Timestamp, e.Details,
	)
	if err == nil && s.rdb != nil {
		data, _ := json.Marshal(e)
		s.rdb.LPush(s.ctx, "events:recent", data)
		s.rdb.LTrim(s.ctx, "events:recent", 0, 99)
	}
	return err
}

func (s *PostgresStore) List(eventType, service string, limit, offset int) ([]Event, error) {
	query := "SELECT id, type, service, timestamp, details FROM events"
	var args []interface{}
	argIdx := 1
	var conditions []string

	if eventType != "" {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, eventType)
		argIdx++
	}
	if service != "" {
		conditions = append(conditions, fmt.Sprintf("service = $%d", argIdx))
		args = append(args, service)
		argIdx++
	}
	if len(conditions) > 0 {
		query += " WHERE "
		for i, cond := range conditions {
			if i > 0 {
				query += " AND "
			}
			query += cond
		}
	}

	query += " ORDER BY timestamp DESC"
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.Type, &e.Service, &e.Timestamp, &e.Details); err != nil {
			continue
		}
		events = append(events, e)
	}
	return events, nil
}

func (s *PostgresStore) GetByID(id string) (Event, error) {
	var e Event
	err := s.db.QueryRow(
		"SELECT id, type, service, timestamp, details FROM events WHERE id = $1", id,
	).Scan(&e.ID, &e.Type, &e.Service, &e.Timestamp, &e.Details)
	return e, err
}

func (s *PostgresStore) Stats() (map[string]int, int, error) {
	rows, err := s.db.Query(`
		SELECT type, COUNT(*) as count
		FROM events WHERE timestamp > NOW() - INTERVAL '5 minutes'
		GROUP BY type
	`)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	stats := make(map[string]int)
	for rows.Next() {
		var eType string
		var count int
		rows.Scan(&eType, &count)
		stats[eType] = count
	}

	var total int
	s.db.QueryRow("SELECT COUNT(*) FROM events").Scan(&total)
	return stats, total, nil
}

type MemoryStore struct {
	mu     sync.RWMutex
	events []Event
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		events: make([]Event, 0, 100),
	}
}

func (s *MemoryStore) Insert(e Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, e)
	return nil
}

func (s *MemoryStore) List(eventType, service string, limit, offset int) ([]Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var filtered []Event
	for _, e := range s.events {
		if eventType != "" && e.Type != eventType {
			continue
		}
		if service != "" && e.Service != service {
			continue
		}
		filtered = append(filtered, e)
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Timestamp.After(filtered[j].Timestamp)
	})

	if offset >= len(filtered) {
		return []Event{}, nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end], nil
}

func (s *MemoryStore) GetByID(id string) (Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.events {
		if e.ID == id {
			return e, nil
		}
	}
	return Event{}, sql.ErrNoRows
}

func (s *MemoryStore) Stats() (map[string]int, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := make(map[string]int)
	cutoff := time.Now().Add(-5 * time.Minute)

	for _, e := range s.events {
		if e.Timestamp.After(cutoff) {
			stats[e.Type]++
		}
	}

	return stats, len(s.events), nil
}

var store EventStore

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func main() {
	port := getEnv("PORT", "8084")

	pgStore, err := NewPostgresStore()
	if err == nil {
		store = pgStore
		log.Println("Using PostgreSQL storage")
	} else {
		log.Printf("PostgreSQL not available (%v), using in-memory storage", err)
		store = NewMemoryStore()
		log.Println("Using in-memory storage")
	}

	app := fiber.New(fiber.Config{AppName: "event-service"})
	app.Use(cors.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "ONLINE",
			"service":   "event-service",
			"uptime":    int64(time.Since(time.Now()).Seconds()),
			"lastCheck": time.Now(),
		})
	})

	app.Post("/events", func(c *fiber.Ctx) error {
		var req CreateEventRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
		}
		if req.Type == "" || req.Service == "" {
			return c.Status(400).JSON(fiber.Map{"error": "type and service are required"})
		}

		e := Event{
			ID:      uuid.New().String(),
			Type:    req.Type,
			Service: req.Service,
		}
		e.Timestamp = time.Now()
		if req.Timestamp != "" {
			if parsed, err := time.Parse(time.RFC3339, req.Timestamp); err == nil {
				e.Timestamp = parsed
			}
		}
		if req.Details != "" {
			e.Details = json.RawMessage(req.Details)
		} else {
			e.Details = json.RawMessage(`{}`)
		}

		if err := store.Insert(e); err != nil {
			log.Printf("Failed to insert event: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to store event"})
		}

		return c.Status(201).JSON(fiber.Map{
			"id": e.ID, "type": e.Type, "service": e.Service, "timestamp": e.Timestamp,
		})
	})

	app.Get("/events", func(c *fiber.Ctx) error {
		eventType := c.Query("type")
		service := c.Query("service")
		limit := c.QueryInt("limit", 50)
		offset := c.QueryInt("offset", 0)

		events, err := store.List(eventType, service, limit, offset)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch events"})
		}
		return c.JSON(events)
	})

	app.Get("/events/:id", func(c *fiber.Ctx) error {
		e, err := store.GetByID(c.Params("id"))
		if err == sql.ErrNoRows {
			return c.Status(404).JSON(fiber.Map{"error": "Event not found"})
		}
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch event"})
		}
		return c.JSON(e)
	})

	app.Get("/events/stats/recent", func(c *fiber.Ctx) error {
		stats, total, err := store.Stats()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch stats"})
		}
		return c.JSON(fiber.Map{"recent5min": stats, "total": total})
	})

	log.Printf("Event service starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
