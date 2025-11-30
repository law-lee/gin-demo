package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// User represents a user in our system
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Error   string      `json:"error,omitempty"`
	Code    int         `json:"code,omitempty"`
}

// In-memory storage
var users = []User{
	{ID: 1, Name: "John Doe", Email: "john@example.com", Age: 30},
	{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Age: 25},
	{ID: 3, Name: "Bob Wilson", Email: "bob@example.com", Age: 35},
}
var nextID = 4

func main() {
	// TODO: Create Gin router
	router := gin.Default()

	// TODO: Setup routes
	// GET /users - Get all users
	router.GET("/users", getAllUsers)
	// GET /users/:id - Get user by ID
	router.GET("/users/:id", getUserByID)
	// POST /users - Create new user
	router.POST("/users", createUser)
	// PUT /users/:id - Update user
	router.PUT("/users/:id", updateUser)
	// DELETE /users/:id - Delete user
	router.DELETE("/users/:id")
	// GET /users/search - Search users by name
	router.GET("/users/search", searchUsers)

	// TODO: Start server on port 8080
	router.Run()
}

// TODO: Implement handler functions

// getAllUsers handles GET /users
func getAllUsers(c *gin.Context) {
	// TODO: Return all users
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    users,
	})
}

// getUserByID handles GET /users/:id
func getUserByID(c *gin.Context) {
	// TODO: Get user by ID
	// Handle invalid ID format
	// Return 404 if user not found
	userId := c.Param("id")
	uID, err := strconv.ParseInt(userId, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Message: "invalid ID format",
			Error:   "invalid ID format",
		})
		return
	}
	user, _ := findUserByID(int(uID))
	if user == nil {
		c.JSON(http.StatusNotFound, Response{
			Success: false,
			Error:   "user not found",
		})
		return
	}
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    user,
	})
}

// createUser handles POST /users
func createUser(c *gin.Context) {
	// TODO: Parse JSON request body
	// Validate required fields
	// Add user to storage
	// Return created user
	var user User
	if err := c.ShouldBind(&user); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "user bind failed",
		})
		return
	}
	if err := validateUser(user); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Data:    nil,
			Error:   "Validate required fields failed",
		})
		return
	}
	user.ID = nextID
	nextID++
	users = append(users, user)
	c.JSON(http.StatusCreated, Response{
		Success: true,
		Data:    user,
		Message: "User create success",
	})
}

// updateUser handles PUT /users/:id
func updateUser(c *gin.Context) {
	// TODO: Get user ID from path
	// Parse JSON request body
	// Find and update user
	// Return updated user
	userId := c.Param("id")
	uID, err := strconv.ParseInt(userId, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "invalid ID format",
		})
		return
	}
	var user User
	if err = c.ShouldBind(&user); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "user validated failed",
		})
		return
	}
	var updateUser *User
	for i := range users {
		if uID == int64(users[i].ID) {
			updateUser = &users[i]
			users[i].Age = user.Age
			users[i].Email = user.Email
			users[i].Name = user.Name
			break
		}
	}
	if updateUser == nil {
		c.JSON(http.StatusNotFound, Response{
			Success: false,
		})
	}
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    user,
	})
}

// deleteUser handles DELETE /users/:id
func deleteUser(c *gin.Context) {
	// TODO: Get user ID from path
	// Find and remove user
	// Return success message
	userId := c.Param("id")
	uID, err := strconv.ParseInt(userId, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "invalid ID format",
		})
		return
	}
	user, _ := findUserByID(int(uID))
	if user == nil {
		c.JSON(http.StatusNotFound, Response{
			Success: false,
		})
		return
	}
	newUsers := make([]User, 0)
	for _, u := range users {
		if uID != int64(u.ID) {
			newUsers = append(newUsers, u)
		}
	}
	users = newUsers
	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: "successfully delete user",
	})
}

// searchUsers handles GET /users/search?name=value
func searchUsers(c *gin.Context) {
	// TODO: Get name query parameter
	// Filter users by name (case-insensitive)
	// Return matching users
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, Response{
			Success: false,
		})
		return
	}
	var fusers []User
	for _, u := range users {
		if strings.Contains(strings.ToLower(u.Name), strings.ToLower(name)) {
			fusers = append(fusers, u)
		}
	}
	if len(fusers) == 0 {
		c.JSON(http.StatusOK, Response{
			Success: true,
			Data: []interface{}{},
		})
		return
	}
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    fusers,
	})
}

// Helper function to find user by ID
func findUserByID(id int) (*User, int) {
	// TODO: Implement user lookup
	// Return user pointer and index, or nil and -1 if not found
	var user *User
	var index int
	for i, u := range users {
		if id == u.ID {
			user = &u
			index = i
			break
		}
	}
	if user == nil {
		return nil, -1
	}
	return user, index
}

// Helper function to validate user data
func validateUser(user User) error {
	// TODO: Implement validation
	// Check required fields: Name, Email
	// Validate email format (basic check)
	if user.Name == "" || user.Email == "" {
		return fmt.Errorf("name and email are required")
	}
	if !strings.Contains(user.Email, "@") {
		return fmt.Errorf("email validate failed")
	}
	return nil
}
