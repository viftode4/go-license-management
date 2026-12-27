package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// A handler that honours the request context and writes its response after
// the timeout has fired. The middleware writes the 504 from its own goroutine
// while the handler goroutine (still inside ctx.Next) writes to the same
// gin.Context and ResponseRecorder. Run with -race.
func TestH3TimeoutMWLateHandlerWrite(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(TimeoutMW())
	router.GET("/late", func(c *gin.Context) {
		<-c.Request.Context().Done()
		time.Sleep(50 * time.Millisecond)
		c.JSON(http.StatusOK, gin.H{"message": "late"})
	})

	req := httptest.NewRequest(http.MethodGet, "/late", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	time.Sleep(100 * time.Millisecond) // let the handler goroutine finish its late write

	if w.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want 504", w.Code)
	}
}
