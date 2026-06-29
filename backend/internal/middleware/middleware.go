package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/maths-lms/backend/internal/apperrors"
	"github.com/maths-lms/backend/internal/auth"
	"github.com/maths-lms/backend/internal/models"
)

func CORS(origins string) gin.HandlerFunc {
	allowed := parseOrigins(origins)
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		origin := c.GetHeader("Origin")
		// Platform admin is internal (port-forward / random ports) — reflect request origin.
		if origin != "" && (allowed[origin] || strings.HasPrefix(path, "/api/v1/platform")) {
			c.Header("Access-Control-Allow-Origin", origin)
		} else if origins == "*" {
			c.Header("Access-Control-Allow-Origin", "*")
		} else if origins != "" {
			c.Header("Access-Control-Allow-Origin", origins)
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Header("Access-Control-Allow-Credentials", "true")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func parseOrigins(origins string) map[string]bool {
	m := make(map[string]bool)
	for _, o := range strings.Split(origins, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			m[o] = true
		}
	}
	return m
}

func Auth(authSvc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			apperrors.Abort(c, http.StatusUnauthorized, apperrors.CodeAuthMissingToken, nil)
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := authSvc.ParseToken(token)
		if err != nil {
			apperrors.Abort(c, http.StatusUnauthorized, apperrors.CodeAuthInvalidToken, err)
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("school_id", claims.SchoolID)
		c.Set("role", string(claims.Role))
		c.Next()
	}
}

func RequireRoles(roles ...models.Role) gin.HandlerFunc {
	allowed := make(map[string]bool)
	for _, r := range roles {
		allowed[string(r)] = true
	}
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		if !allowed[role.(string)] {
			apperrors.Abort(c, http.StatusForbidden, apperrors.CodeAuthForbidden, nil)
			return
		}
		c.Next()
	}
}

func PlatformAuth(authSvc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			apperrors.Abort(c, http.StatusUnauthorized, apperrors.CodeAuthMissingToken, nil)
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := authSvc.ParsePlatformToken(token)
		if err != nil {
			apperrors.Abort(c, http.StatusUnauthorized, apperrors.CodeAuthInvalidToken, err)
			return
		}
		c.Set("platform_admin_id", claims.AdminID)
		c.Set("platform_admin_username", claims.Username)
		c.Next()
	}
}

type rateLimiter struct {
	mu       sync.Mutex
	requests map[string][]time.Time
	limit    int
	window   time.Duration
}

func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	rl := &rateLimiter{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
	}
	return func(c *gin.Context) {
		key := c.ClientIP()
		rl.mu.Lock()
		now := time.Now()
		cutoff := now.Add(-rl.window)
		times := rl.requests[key]
		filtered := times[:0]
		for _, t := range times {
			if t.After(cutoff) {
				filtered = append(filtered, t)
			}
		}
		if len(filtered) >= rl.limit {
			rl.mu.Unlock()
			apperrors.Abort(c, http.StatusTooManyRequests, apperrors.CodeAuthRateLimited, nil)
			return
		}
		rl.requests[key] = append(filtered, now)
		rl.mu.Unlock()
		c.Next()
	}
}
