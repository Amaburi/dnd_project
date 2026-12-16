package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

// Single trusted operator. This credential grants access to every campaign.
func Operator(token string) gin.HandlerFunc {
	expected := sha256.Sum256([]byte("Bearer " + token))
	return func(c *gin.Context) {
		headers := c.Request.Header.Values("Authorization")
		got := sha256.Sum256([]byte(c.GetHeader("Authorization")))
		if len(token) < 32 || len(headers) != 1 || subtle.ConstantTimeCompare(expected[:], got[:]) != 1 {
			c.Header("WWW-Authenticate", "Bearer")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Header("Cache-Control", "no-store")
		const maxBody = 1 << 20
		if c.Request.ContentLength > maxBody {
			c.AbortWithStatusJSON(413, gin.H{"error": "request too large"})
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)
		c.Next()
	}
}

// Exclude overlapping HTTP mutations for one campaign within this server.
// A busy response must be reconciled before resubmitting a command.
func CampaignWriter() gin.HandlerFunc {
	var busy sync.Map
	return func(c *gin.Context) {
		id := strings.ToLower(c.Param("id"))
		if id == "" || c.Request.Method == http.MethodGet {
			c.Next()
			return
		}
		if _, loaded := busy.LoadOrStore(id, true); loaded {
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "campaign busy"})
			return
		}
		defer busy.Delete(id)
		c.Next()
	}
}
