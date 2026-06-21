package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type ServiceConfig struct {
	Name string
	URL  string
}

type AggregatedService struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	Uptime    int64  `json:"uptime"`
	LastCheck string `json:"lastCheck"`
	Latency   int64  `json:"latency,omitempty"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	services := []ServiceConfig{
		{Name: "catalog-service", URL: getEnvOrDefault("CATALOG_URL", "http://localhost:8081")},
		{Name: "stream-service", URL: getEnvOrDefault("STREAM_URL", "http://localhost:8082")},
		{Name: "recommendation-service", URL: getEnvOrDefault("RECOMMENDATION_URL", "http://localhost:8083")},
		{Name: "event-service", URL: getEnvOrDefault("EVENT_URL", "http://localhost:8084")},
		{Name: "monitoring-service", URL: getEnvOrDefault("MONITORING_URL", "http://localhost:8085")},
		{Name: "recovery-service", URL: getEnvOrDefault("RECOVERY_URL", "http://localhost:8086")},
	}

	app := fiber.New(fiber.Config{
		AppName: "api-gateway",
	})

	app.Use(cors.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "ONLINE",
			"service":   "api-gateway",
			"uptime":    int64(time.Since(time.Now()).Seconds()),
			"lastCheck": time.Now(),
			"services":  len(services),
		})
	})

	app.Get("/api/services", func(c *fiber.Ctx) error {
		results := make([]AggregatedService, 0)
		client := &http.Client{Timeout: 3 * time.Second}

		for _, svc := range services {
			start := time.Now()
			resp, err := client.Get(svc.URL + "/health")
			latency := time.Since(start).Milliseconds()

			agg := AggregatedService{
				Name:    svc.Name,
				Latency: latency,
			}

			if err != nil {
				agg.Status = "OFFLINE"
				agg.LastCheck = time.Now().Format(time.RFC3339)
			} else {
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()

				var data map[string]interface{}
				if err := json.Unmarshal(body, &data); err == nil {
					if status, ok := data["status"].(string); ok {
						agg.Status = status
					} else {
						agg.Status = "ONLINE"
					}
					if uptime, ok := data["uptime"].(float64); ok {
						agg.Uptime = int64(uptime)
					}
				}
				agg.LastCheck = time.Now().Format(time.RFC3339)
			}
			results = append(results, agg)
		}

		return c.JSON(results)
	})

	app.Get("/api/services/:name", func(c *fiber.Ctx) error {
		name := c.Params("name")
		for _, svc := range services {
			if svc.Name == name {
				resp, err := http.Get(svc.URL + "/health")
				if err != nil {
					return c.Status(503).JSON(fiber.Map{"error": "Service unreachable"})
				}
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				var data interface{}
				json.Unmarshal(body, &data)
				return c.JSON(data)
			}
		}
		return c.Status(404).JSON(fiber.Map{"error": "Service not found"})
	})

	app.Post("/api/services/:name/toggle", func(c *fiber.Ctx) error {
		return proxyServiceAction(c, services, "__toggle")
	})

	app.Post("/api/services/:name/recover", func(c *fiber.Ctx) error {
		return proxyServiceAction(c, services, "__recover")
	})

	app.Post("/api/services/:name/simulate/latency", func(c *fiber.Ctx) error {
		return proxyServiceAction(c, services, "__simulate/latency?ms="+c.Query("ms", "2000"))
	})

	app.Post("/api/services/:name/simulate/error", func(c *fiber.Ctx) error {
		return proxyServiceAction(c, services, "__simulate/error")
	})

	app.Post("/api/services/:name/simulate/reset", func(c *fiber.Ctx) error {
		return proxyServiceAction(c, services, "__simulate/reset")
	})

	app.All("/api/events*", func(c *fiber.Ctx) error {
		return proxyToService(c, getServiceURL(services, "event-service"), "/api")
	})

	app.All("/api/movies*", func(c *fiber.Ctx) error {
		return proxyToService(c, getServiceURL(services, "catalog-service"), "/api")
	})

	app.All("/api/stream*", func(c *fiber.Ctx) error {
		return proxyToService(c, getServiceURL(services, "stream-service"), "/api")
	})

	app.All("/api/recommendations*", func(c *fiber.Ctx) error {
		return proxyToService(c, getServiceURL(services, "recommendation-service"), "/api")
	})

	app.All("/api/monitoring*", func(c *fiber.Ctx) error {
		return proxyToService(c, getServiceURL(services, "monitoring-service"), "/api/monitoring")
	})

	app.All("/api/recovery*", func(c *fiber.Ctx) error {
		return proxyToService(c, getServiceURL(services, "recovery-service"), "/api/recovery")
	})

	log.Printf("API Gateway starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func getServiceURL(services []ServiceConfig, name string) string {
	for _, s := range services {
		if s.Name == name {
			return s.URL
		}
	}
	return ""
}

func proxyToService(c *fiber.Ctx, baseURL, stripPrefix string) error {
	if baseURL == "" {
		return c.Status(502).JSON(fiber.Map{"error": "Service not configured"})
	}
	path := strings.TrimPrefix(c.Path(), stripPrefix)
	target := baseURL + path
	if len(c.Request().URI().QueryString()) > 0 {
		target += "?" + string(c.Request().URI().QueryString())
	}

	client := &http.Client{Timeout: 10 * time.Second}
	bodyBytes := []byte(c.Body())
	req, err := http.NewRequest(c.Method(), target, bytes.NewReader(bodyBytes))
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": "Failed to create request"})
	}
	c.Request().Header.VisitAll(func(key, val []byte) {
		req.Header.Set(string(key), string(val))
	})

	resp, err := client.Do(req)
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": "Service unreachable"})
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	c.Status(resp.StatusCode)
	for key, values := range resp.Header {
		for _, v := range values {
			c.Set(key, v)
		}
	}
	return c.Send(body)
}

func proxyServiceAction(c *fiber.Ctx, services []ServiceConfig, action string) error {
	name := c.Params("name")
	for _, svc := range services {
		if svc.Name == name {
			url := svc.URL + "/" + action
			if strings.Contains(action, "?") {
				parts := strings.SplitN(action, "?", 2)
				url = svc.URL + "/" + parts[0] + "?" + parts[1]
			}
			resp, err := http.Post(url, "application/json", nil)
			if err != nil {
				return c.Status(502).JSON(fiber.Map{"error": "Service unreachable"})
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			var data interface{}
			json.Unmarshal(body, &data)
			return c.Status(resp.StatusCode).JSON(data)
		}
	}
	return c.Status(404).JSON(fiber.Map{"error": "Service not found"})
}

func getEnvOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
