package serve

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestTimeoutIsInMilliseconds(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for name, tc := range map[string]struct {
		milliseconds int64
		want         int
	}{
		"within timeout": {milliseconds: 5000, want: http.StatusOK},
		"over timeout":   {milliseconds: 1, want: http.StatusRequestTimeout},
	} {
		t.Run(name, func(t *testing.T) {
			router := gin.New()
			router.Use(timeoutMiddleware(tc.milliseconds))
			router.GET("/", func(c *gin.Context) {
				time.Sleep(50 * time.Millisecond)
				c.Status(http.StatusOK)
			})

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

			assert.Equal(t, tc.want, w.Code)
		})
	}
}
