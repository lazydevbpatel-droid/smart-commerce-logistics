package httpserver

import (
 "context"
 "log/slog"
 "net/http"
 "time"

 "github.com/gin-gonic/gin"
 "github.com/jackc/pgx/v5/pgxpool"
)

type healthResponse struct { Status string `json:"status"` }

func NewHandler(pool *pgxpool.Pool, log *slog.Logger, environment string) http.Handler {
 if environment == "production" { gin.SetMode(gin.ReleaseMode) } else { gin.SetMode(gin.DebugMode) }
 router := gin.New()
 router.Use(gin.Recovery(), requestLogger(log))
 router.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, healthResponse{Status:"ok"}) })
 router.GET("/ready", func(c *gin.Context) {
  ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second); defer cancel()
  if err := pool.Ping(ctx); err != nil {
   c.JSON(http.StatusServiceUnavailable, gin.H{"status":"not_ready", "dependency":"database"}); return
  }
  c.JSON(http.StatusOK, healthResponse{Status:"ready"})
 })
 v1 := router.Group("/api/v1")
 v1.GET("/", func(c *gin.Context) {
  c.JSON(http.StatusOK, gin.H{"name":"Smart Commerce & Logistics Platform", "version":"v1"})
 })
 return router
}

func requestLogger(log *slog.Logger) gin.HandlerFunc {
 return func(c *gin.Context) {
  start := time.Now()
  c.Next()
  log.Info("HTTP request", "method", c.Request.Method, "path", c.Request.URL.Path,
   "status", c.Writer.Status(), "duration_ms", time.Since(start).Milliseconds())
 }
}
