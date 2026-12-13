package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCampaignWriterRejectsOverlapAndReleases(t *testing.T) {
	engine := gin.New()
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	engine.POST("/:id", CampaignWriter(), func(c *gin.Context) {
		if c.GetHeader("Wait") == "yes" {
			close(entered)
			<-release
		}
		c.Status(http.StatusNoContent)
	})
	call := func(path, wait string) int {
		req := httptest.NewRequest("POST", path, nil)
		req.Header.Set("Wait", wait)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		return rec.Code
	}
	go func() { defer close(done); call("/a", "yes") }()
	<-entered
	if call("/A", "") != 409 || call("/b", "") != 204 {
		t.Error("incorrect lock scope")
	}
	close(release)
	<-done
	if call("/a", "") != 204 {
		t.Fatal("campaign still busy")
	}
}
