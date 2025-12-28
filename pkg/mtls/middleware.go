package mtls

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// VerifyClientCert middleware validates client certificate CN
func VerifyClientCert(allowedCNs []string) gin.HandlerFunc {
	cnSet := make(map[string]bool)
	for _, cn := range allowedCNs {
		cnSet[cn] = true
	}

	return func(c *gin.Context) {
		if c.Request.TLS == nil || len(c.Request.TLS.PeerCertificates) == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "client certificate required",
				"code":  "MTLS_REQUIRED",
			})
			return
		}

		clientCert := c.Request.TLS.PeerCertificates[0]
		cn := clientCert.Subject.CommonName

		if len(allowedCNs) > 0 && !cnSet[cn] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "client certificate not authorized",
				"code":  "MTLS_FORBIDDEN",
				"cn":    cn,
			})
			return
		}

		// Add cert info to context
		c.Set("client_cn", cn)
		c.Set("client_cert_serial", clientCert.SerialNumber.String())

		c.Next()
	}
}

// ExtractClientCN gets the client CN from context
func ExtractClientCN(c *gin.Context) string {
	if cn, exists := c.Get("client_cn"); exists {
		return cn.(string)
	}
	return ""
}
