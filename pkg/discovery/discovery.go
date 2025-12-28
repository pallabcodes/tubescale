package discovery

import (
	"fmt"
	"os"
	"strings"
)

// ServiceConfig holds service discovery configuration
type ServiceConfig struct {
	Name     string
	Host     string
	Port     string
	Protocol string // http or https
}

// Resolver resolves service names to URLs
type Resolver struct {
	services map[string]ServiceConfig
	env      string // kubernetes, docker, local
}

// NewResolver creates a service resolver
func NewResolver() *Resolver {
	env := os.Getenv("DEPLOYMENT_ENV")
	if env == "" {
		env = "local"
	}
	return &Resolver{
		services: make(map[string]ServiceConfig),
		env:      env,
	}
}

// Register registers a service
func (r *Resolver) Register(name string, cfg ServiceConfig) {
	r.services[name] = cfg
}

// Resolve returns the URL for a service
func (r *Resolver) Resolve(name string) string {
	// 1. Check environment variable override
	envKey := strings.ToUpper(name) + "_SERVICE_URL"
	if url := os.Getenv(envKey); url != "" {
		return url
	}

	// 2. Check registered config
	if cfg, ok := r.services[name]; ok {
		return fmt.Sprintf("%s://%s:%s", cfg.Protocol, cfg.Host, cfg.Port)
	}

	// 3. Use Kubernetes DNS pattern
	if r.env == "kubernetes" {
		return fmt.Sprintf("http://%s.default.svc.cluster.local", name)
	}

	// 4. Use Docker Compose pattern
	if r.env == "docker" {
		return fmt.Sprintf("http://%s:8080", name)
	}

	// 5. Default to localhost
	return fmt.Sprintf("http://localhost:8080")
}

// DefaultServices returns common TubeScale services
func DefaultServices() *Resolver {
	r := NewResolver()
	r.Register("metadata-service", ServiceConfig{
		Name: "metadata-service", Host: "localhost", Port: "3001", Protocol: "http",
	})
	r.Register("upload-service", ServiceConfig{
		Name: "upload-service", Host: "localhost", Port: "3002", Protocol: "http",
	})
	r.Register("user-service", ServiceConfig{
		Name: "user-service", Host: "localhost", Port: "3003", Protocol: "http",
	})
	return r
}
