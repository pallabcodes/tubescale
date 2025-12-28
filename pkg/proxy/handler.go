package proxy

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tubescale/pkg/errors"
	"go.uber.org/zap"
)

func (p *Proxy) doProxy(c *gin.Context, service *ServiceConfig, pathPrefix string) {
	targetPath := strings.TrimPrefix(c.Request.URL.Path, pathPrefix)
	targetURL, err := url.Parse(service.BaseURL + targetPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errors.Internal("invalid target URL"))
		return
	}
	targetURL.RawQuery = c.Request.URL.RawQuery

	ctx, cancel := context.WithTimeout(c.Request.Context(), service.Timeout)
	defer cancel()

	proxyReq, err := http.NewRequestWithContext(ctx, c.Request.Method, targetURL.String(), c.Request.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errors.Internal("failed to create request"))
		return
	}

	copyHeaders(c.Request.Header, proxyReq.Header)
	proxyReq.Header.Set("X-Forwarded-For", c.ClientIP())
	if correlationID, exists := c.Get("correlation_id"); exists {
		proxyReq.Header.Set("X-Correlation-ID", correlationID.(string))
	}

	var resp *http.Response
	err = service.CircuitBreaker.Execute(func() error {
		var reqErr error
		resp, reqErr = p.client.Do(proxyReq)
		return reqErr
	})

	if err != nil {
		p.logger.Error("Proxy request failed", zap.String("service", service.Name), zap.Error(err))
		if ctx.Err() == context.DeadlineExceeded {
			c.JSON(http.StatusGatewayTimeout, errors.Timeout(service.Name))
		} else {
			c.JSON(http.StatusBadGateway, errors.New(errors.CodeUnavailable, "service unavailable"))
		}
		return
	}
	defer resp.Body.Close()

	copyHeaders(resp.Header, c.Writer.Header())
	c.Status(resp.StatusCode)
	io.Copy(c.Writer, resp.Body)
}

func copyHeaders(src, dst http.Header) {
	hopByHop := map[string]bool{
		"Connection": true, "Keep-Alive": true, "Transfer-Encoding": true, "Upgrade": true,
	}
	for key, values := range src {
		if hopByHop[key] {
			continue
		}
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}
