package proxy

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tubescale/pkg/circuitbreaker"
	"github.com/tubescale/pkg/errors"
	"go.uber.org/zap"
)

// ServiceConfig holds configuration for a backend service
type ServiceConfig struct {
	Name           string
	BaseURL        string
	Timeout        time.Duration
	CircuitBreaker *circuitbreaker.CircuitBreaker
}

// Proxy handles reverse proxy requests to backend services
type Proxy struct {
	services map[string]*ServiceConfig
	client   *http.Client
	logger   *zap.Logger
}

// NewProxy creates a new reverse proxy
func NewProxy(logger *zap.Logger) *Proxy {
	return &Proxy{
		services: make(map[string]*ServiceConfig),
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		logger: logger,
	}
}

// RegisterService registers a backend service
func (p *Proxy) RegisterService(cfg ServiceConfig) {
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.CircuitBreaker == nil {
		cfg.CircuitBreaker = circuitbreaker.New(cfg.Name, circuitbreaker.DefaultConfig())
	}
	p.services[cfg.Name] = &cfg
}

// Forward creates a Gin handler that proxies to the specified service
func (p *Proxy) Forward(serviceName, pathPrefix string) gin.HandlerFunc {
	return func(c *gin.Context) {
		service, ok := p.services[serviceName]
		if !ok {
			c.JSON(http.StatusInternalServerError, errors.Internal("unknown service"))
			return
		}
		if service.CircuitBreaker.State() == circuitbreaker.StateOpen {
			c.JSON(http.StatusServiceUnavailable, errors.CircuitOpen(serviceName))
			return
		}
		p.doProxy(c, service, pathPrefix)
	}
}
