package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/time/rate"
)

// Article represents a blog article
type Article struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// APIResponse represents a standard API response
type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Message   string      `json:"message,omitempty"`
	Error     string      `json:"error,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
}

// In-memory storage
var articles = []Article{
	{ID: 1, Title: "Getting Started with Go", Content: "Go is a programming language...", Author: "John Doe", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	{ID: 2, Title: "Web Development with Gin", Content: "Gin is a web framework...", Author: "Jane Smith", CreatedAt: time.Now(), UpdatedAt: time.Now()},
}
var nextID = 3
var totalRequest int64

func main() {
	// TODO: Create Gin router without default middleware
	// Use gin.New() instead of gin.Default()
	router := gin.New()

	// TODO: Setup custom middleware in correct order
	// 1. ErrorHandlerMiddleware (first to catch panics)
	// 2. RequestIDMiddleware
	// 3. LoggingMiddleware
	// 4. CORSMiddleware
	// 5. RateLimitMiddleware
	// 6. ContentTypeMiddleware
	router.Use(ErrorHandlerMiddleware())
	router.Use(RequestIDMiddleware())
	router.Use(LoggingMiddleware())
	router.Use(CORSMiddleware())
	router.Use(RateLimitMiddleware())
	router.Use(ContentTypeMiddleware())

	// TODO: Setup route groups
	// Public routes (no authentication required)
	public := router.Group("/")
	// Protected routes (require authentication)
	protected := router.Group("/")
	protected.Use(AuthMiddleware())

	// TODO: Define routes
	// Public: GET /ping, GET /articles, GET /articles/:id
	public.GET("/ping", ping)
	public.GET("/articles", getArticles)
	public.GET("/articles/:id", getArticle)
	// Protected: POST /articles, PUT /articles/:id, DELETE /articles/:id, GET /admin/stats
	protected.POST("/articles", createArticle)
	protected.PUT("/articles/:id", updateArticle)
	protected.DELETE("/articles/:id", deleteArticle)
	protected.GET("/admin/stats", getStats)

	// TODO: Start server on port 8080
	router.Run()
}

// TODO: Implement middleware functions

// RequestIDMiddleware generates a unique request ID for each request
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Generate UUID for request ID
		// Use github.com/google/uuid package
		// Store in context as "request_id"
		// Add to response header as "X-Request-ID"
		requestID := uuid.New().String()
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		totalRequest++
		c.Next()
	}
}

// LoggingMiddleware logs all requests with timing information
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Capture start time
		now := time.Now()
		c.Next()

		// TODO: Calculate duration and log request
		duration := time.Since(now)
		// Format: [REQUEST_ID] METHOD PATH STATUS DURATION IP USER_AGENT

		log.Printf("[%s] %s %s %d %d %s %s",
			c.GetString("request_id"), c.Request.Method, c.Request.URL.Path,
			c.Writer.Status(), duration, c.ClientIP(), c.Request.UserAgent(),
		)
	}
}

// AuthMiddleware validates API keys for protected routes
func AuthMiddleware() gin.HandlerFunc {
	// TODO: Define valid API keys and their roles
	// "admin-key-123" -> "admin"
	// "user-key-456" -> "user"
	var validAPIKeys = map[string]string{"admin-key-123": "admin", "user-key-456": "user"}

	return func(c *gin.Context) {
		// TODO: Get API key from X-API-Key header
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.JSON(401, gin.H{
				"error": "API key required",
			})
			c.Abort()
			return
		}
		// TODO: Validate API key
		// TODO: Return 401 if invalid or missing
		role, ok := validAPIKeys[apiKey]
		if !ok {
			c.JSON(401, gin.H{
				"error": "Invalid API key",
			})
			c.Abort()
			return
		}
		// TODO: Set user role in context
		c.Set("user_role", role)

		c.Next()
	}
}

// CORSMiddleware handles cross-origin requests
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Set CORS headers
		// Allow origins: http://localhost:3000, https://myblog.com
		origin := c.Request.Header.Get("Origin")
		// define allowed origins
		allowedOrigins := map[string]bool{
			"http://localhost:3000": true,
			"https://myblog.com":    true,
		}

		if allowedOrigins[origin] {
			c.Header("Access-Control-Allow-Origin", origin)
		}
		// Allow methods: GET, POST, PUT, DELETE, OPTIONS
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// Allow headers: Content-Type, X-API-Key, X-Request-ID
		c.Header("Access-Control-Allow-Headers", "Content-Type, X-API-Key, X-Request-ID")

		// TODO: Handle preflight OPTIONS requests
		if c.Request.Method == "OPTIONS" {
			c.Status(204)
			c.Abort()
			return
		}

		c.Next()
	}
}

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
	// remaining tokens in the current window
	remaining int
	// unix timestamp when the window resets
	reset int64
}

type RateLimiter struct {
	visitors map[string]*visitor
	mu       sync.RWMutex
}

// getVisitor returns the visitor struct for an IP, creating it if missing.
// It initializes remaining tokens and a reset time (1 minute window).
func (rl *RateLimiter) getVisitor(ip string) *visitor {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	v, exists := rl.visitors[ip]
	if !exists {
		limiter := rate.NewLimiter(rate.Every(1*time.Minute), 100)
		vis := &visitor{
			limiter:  limiter,
			lastSeen: time.Now(),
			// remaining tokens equal to burst (100)
			remaining: limiter.Burst(),
			// reset after 1 minute
			reset: time.Now().Add(1 * time.Minute).Unix(),
		}
		rl.visitors[ip] = vis
		return vis
	}

	v.lastSeen = time.Now()
	return v
}

// RateLimitMiddleware implements rate limiting per IP
// It creates a RateLimiter instance per router (closure) so tests/routers don't
// share global limiter state across runs.
func RateLimitMiddleware() gin.HandlerFunc {
	rl := &RateLimiter{visitors: make(map[string]*visitor)}
	// TODO: Implement rate limiting
	// Limit: 100 requests per IP per minute
	return func(c *gin.Context) {
		// Use golang.org/x/time/rate package
		// Set headers: X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset
		// Return 429 if rate limit exceeded
		v := rl.getVisitor(c.ClientIP())

		// Protect updates to visitor fields
		rl.mu.Lock()
		now := time.Now().Unix()
		// If window expired, reset remaining and reset timestamp
		if now >= v.reset {
			v.remaining = v.limiter.Burst()
			v.reset = now + 60
		}

		// Set headers based on visitor state.
		// Report remaining as "tokens left after this request" so tests can
		// interpret the header as the number of additional allowed requests.
		displayedRemaining := v.remaining - 1
		if displayedRemaining < 0 {
			displayedRemaining = 0
		}

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", v.limiter.Burst()))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", displayedRemaining))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", v.reset))

		if v.remaining <= 0 {
			rl.mu.Unlock()
			c.JSON(429, gin.H{"error": "Rate limit exceeded"})
			c.Abort()
			return
		}

		// consume one logical token
		v.remaining--
		rl.mu.Unlock()

		// Also consult the golang rate limiter to keep its internal state
		if !v.limiter.Allow() {
			c.JSON(429, gin.H{"error": "Rate limit exceeded"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// ContentTypeMiddleware validates content type for POST/PUT requests
func ContentTypeMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Check content type for POST/PUT requests
		// Must be application/json
		// Return 415 if invalid content type
		if c.Request.Method == "POST" || c.Request.Method == "PUT" {
			cType := c.GetHeader("Content-Type")

			if !strings.HasPrefix(cType, "application/json") {
				c.JSON(415, gin.H{
					"error": "Content-Type must be application/jso",
					"code":  "INVALID_CONTENT_TYPE",
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// type APIError struct {
// 	StatusCode int    `json:"-"`
// 	Code       string `json:"code"`
// 	Message    string `json:"message"`
// 	Details    string `json:"details,omitempty"`
// }

// func (e APIResponse) Error() string {
// 	return e.Message
// }

// ErrorHandlerMiddleware handles panics and errors
func ErrorHandlerMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		// TODO: Handle panics gracefully
		// Return consistent error response format
		// Include request ID in response
		var apiErr APIResponse

		switch err := recovered.(type) {
		case APIResponse:
			apiErr = err
		case error:
			apiErr = APIResponse{
				Success:   false,
				Error:     "Internal server error",
				Message:   err.Error(),
				RequestID: c.GetString("request_id"),
			}
		default:
			apiErr = APIResponse{
				Success:   false,
				Error:     "PANIC",
				Message:   "Internal server error",
				RequestID: c.GetString("request_id"),
			}
		}
		c.JSON(500, apiErr)
	})
}

// TODO: Implement route handlers

// ping handles GET /ping - health check endpoint
func ping(c *gin.Context) {
	// TODO: Return simple pong response with request ID
	c.JSON(200, APIResponse{
		Success:   true,
		Data:      "pong",
		RequestID: c.GetString("request_id"),
	})
}

// getArticles handles GET /articles - get all articles with pagination
func getArticles(c *gin.Context) {
	// TODO: Implement pagination (optional)
	// TODO: Return articles in standard format
	c.JSON(200, APIResponse{
		Success:   true,
		Data:      articles,
		RequestID: c.GetString("request_id"),
	})

}

// getArticle handles GET /articles/:id - get article by ID
func getArticle(c *gin.Context) {
	// TODO: Get article ID from URL parameter
	// TODO: Find article by ID
	// TODO: Return 404 if not found
	ids := c.Param("id")
	id, err := strconv.ParseInt(ids, 10, 64)
	if err != nil {
		c.JSON(400, APIResponse{
			Success:   false,
			Error:     "id not valid",
			RequestID: c.GetString("request_id"),
		})
		return
	}
	article, _ := findArticleByID(int(id))
	if article == nil {
		c.JSON(404, APIResponse{
			Success:   false,
			Error:     "article not found",
			RequestID: c.GetString("request_id"),
		})
		return
	}
	c.JSON(200, APIResponse{
		Success:   true,
		Data:      article,
		RequestID: c.GetString("request_id"),
	})

}

// createArticle handles POST /articles - create new article (protected)
func createArticle(c *gin.Context) {
	// TODO: Parse JSON request body
	// TODO: Validate required fields
	// TODO: Add article to storage
	// TODO: Return created article
	var article Article
	err := c.BindJSON(&article)
	if err != nil {
		c.JSON(400, APIResponse{
			Success:   false,
			Error:     "bind failed",
			RequestID: c.GetString("request_id"),
		})
		return
	}
	err = validateArticle(article)
	if err != nil {
		c.JSON(400, APIResponse{
			Success:   false,
			Error:     "article validate failed",
			RequestID: c.GetString("request_id"),
		})
		return
	}
	articles = append(articles, article)
	nextID++
	c.JSON(201, APIResponse{
		Success:   true,
		Data:      article,
		RequestID: c.GetString("request_id"),
	})
}

// updateArticle handles PUT /articles/:id - update article (protected)
func updateArticle(c *gin.Context) {
	// TODO: Get article ID from URL parameter
	// TODO: Parse JSON request body
	// TODO: Find and update article
	// TODO: Return updated article
	ids := c.Param("id")
	id, err := strconv.ParseInt(ids, 10, 64)
	if err != nil {
		c.JSON(400, APIResponse{
			Success:   false,
			Error:     "id not valid",
			RequestID: c.GetString("request_id"),
		})
		return
	}
	var article Article
	err = c.ShouldBind(&article)
	if err != nil {
		c.JSON(400, APIResponse{
			Success:   false,
			Error:     "bind failed",
			RequestID: c.GetString("request_id"),
		})
		return
	}
	origin, index := findArticleByID(int(id))
	if origin == nil {
		c.JSON(404, APIResponse{
			Success:   false,
			Error:     "article not found",
			RequestID: c.GetString("request_id"),
		})
		return
	}
	articles[index].Author = article.Author
	articles[index].Content = article.Content
	articles[index].Title = article.Title
	articles[index].UpdatedAt = time.Now()
	c.JSON(200, APIResponse{
		Success:   true,
		Data:      articles[index],
		RequestID: c.GetString("request_id"),
	})
}

// deleteArticle handles DELETE /articles/:id - delete article (protected)
func deleteArticle(c *gin.Context) {
	// TODO: Get article ID from URL parameter
	// TODO: Find and remove article
	// TODO: Return success message
	ids := c.Param("id")
	id, err := strconv.ParseInt(ids, 10, 64)
	if err != nil {
		c.JSON(400, APIResponse{
			Success:   false,
			Error:     "id not valid",
			RequestID: c.GetString("request_id"),
		})
		return
	}

	article, index := findArticleByID(int(id))
	if article == nil {
		c.JSON(404, APIResponse{
			Success:   false,
			Message:   "article not found",
			RequestID: c.GetString("request_id"),
		})
		return
	}
	// 删除 articles 中索引为 index 的元素（带边界检查）
	if index < 0 || index >= len(articles) {
		c.JSON(500, APIResponse{
			Success:   false,
			Error:     "internal error: invalid index",
			RequestID: c.GetString("request_id"),
		})
		return
	}

	// 从切片中移除元素
	articles = append(articles[:index], articles[index+1:]...)
	nextID--
	c.JSON(200, APIResponse{
		Success:   true,
		Message:   "article deleted",
		RequestID: c.GetString("request_id"),
	})
}

// getStats handles GET /admin/stats - get API usage statistics (admin only)
func getStats(c *gin.Context) {
	// TODO: Check if user role is "admin"
	// TODO: Return mock statistics
	stats := map[string]interface{}{
		"total_articles": len(articles),
		"total_requests": totalRequest, // Could track this in middleware
		"uptime":         "24h",
	}

	// TODO: Return stats in standard format
	if c.GetString("user_role") != "admin" {
		c.JSON(403, APIResponse{
			Success:   false,
			Message:   "only admin role can access this page",
			RequestID: c.GetString("request_id"),
		})
	}
	c.JSON(200, APIResponse{
		Success:   true,
		Data:      stats,
		RequestID: c.GetString("request_id"),
	})

}

// Helper functions

// findArticleByID finds an article by ID
func findArticleByID(id int) (*Article, int) {
	// TODO: Implement article lookup
	// Return article pointer and index, or nil and -1 if not found
	for i, article := range articles {
		if article.ID == id {
			return &article, i
		}
	}
	return nil, -1
}

// validateArticle validates article data
func validateArticle(article Article) error {
	// TODO: Implement validation
	// Check required fields: Title, Content, Author
	if article.Title == "" || article.Content == "" || article.Author == "" {
		return fmt.Errorf("article's title, content or author is empty")
	}
	return nil
}
