package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

type Task struct {
	ID        string    `json:"id" firestore:"id"`
	UserID    string    `json:"-" firestore:"userId"`
	Title     string    `json:"title" firestore:"title" binding:"required"`
	Completed bool      `json:"completed" firestore:"completed"`
	CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" firestore:"updatedAt"`
}

type TaskRequest struct {
	Title string `json:"title" binding:"required"`
}

type User struct {
	ID           string    `json:"id" firestore:"id"`
	Name         string    `json:"name" firestore:"name"`
	Email        string    `json:"email" firestore:"email"`
	PasswordHash string    `json:"-" firestore:"passwordHash"`
	CreatedAt    time.Time `json:"createdAt" firestore:"createdAt"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type Session struct {
	ID        string    `json:"id,omitempty" firestore:"id"`
	Token     string    `json:"token" firestore:"token"`
	UserID    string    `json:"userId" firestore:"userId"`
	Email     string    `json:"email" firestore:"email"`
	Name      string    `json:"name" firestore:"name"`
	CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt" firestore:"expiresAt"`
}

var (
	ctx             context.Context
	databaseName    = "todo_app"
	sessionDuration = 7 * 24 * time.Hour
	firestoreClient *firestore.Client
	authClient      *auth.Client
	sessionMu       sync.RWMutex
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	if projectID == "" || projectID == "your-firebase-project-id" {
		log.Println("Warning: FIREBASE_PROJECT_ID not configured. Running in demo mode without Firebase.")
		runDemoMode()
		return
	}

	// Initialize Firebase
	firebaseConfig := &firebase.Config{
		ProjectID: projectID,
	}

	var opt option.ClientOption
	if serviceAccountKey := os.Getenv("FIREBASE_SERVICE_ACCOUNT_KEY"); serviceAccountKey != "" && serviceAccountKey != "{\"type\":\"service_account\",\"project_id\":\"your-project-id\",...}" {
		opt = option.WithCredentialsJSON([]byte(serviceAccountKey))
	} else if _, err := os.Stat("firebase-service-account.json"); err == nil {
		// Check if the service account file exists and is not the template
		content, err := os.ReadFile("firebase-service-account.json")
		if err != nil {
			log.Fatal("Error reading firebase-service-account.json:", err)
		}
		if strings.Contains(string(content), "YOUR_PRIVATE_KEY_HERE") {
			log.Println("Warning: Firebase service account key contains placeholder values. Running in demo mode.")
			runDemoMode()
			return
		}
		opt = option.WithCredentialsJSON(content)
	} else {
		log.Println("Warning: No Firebase credentials found. Running in demo mode.")
		runDemoMode()
		return
	}

	app, err := firebase.NewApp(context.Background(), firebaseConfig, opt)
	if err != nil {
		log.Println("Warning: Error initializing Firebase app:", err)
		log.Println("Running in demo mode.")
		runDemoMode()
		return
	}

	firestoreClient, err = app.Firestore(context.Background())
	if err != nil {
		log.Println("Warning: Error initializing Firestore client:", err)
		log.Println("Running in demo mode.")
		runDemoMode()
		return
	}

	authClient, err = app.Auth(context.Background())
	if err != nil {
		log.Println("Warning: Error initializing Firebase Auth client:", err)
		log.Println("Running in demo mode.")
		runDemoMode()
		return
	}

	fmt.Println("Connected to Firebase!")

	if envDatabaseName := os.Getenv("FIREBASE_DATABASE"); envDatabaseName != "" {
		databaseName = envDatabaseName
	}

	ctx = context.Background()

	if err := ensureDefaultUser(); err != nil {
		log.Fatal("Could not seed default user:", err)
	}

	if err := ensureSessionIndexes(); err != nil {
		log.Fatal("Could not create session indexes:", err)
	}

	router := gin.Default()
	router.Use(corsMiddleware())

	api := router.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", register)
			auth.POST("/login", login)
			auth.GET("/me", authMiddleware(), getCurrentUser)
			auth.POST("/logout", authMiddleware(), logout)
		}

		protected := api.Group("/")
		protected.Use(authMiddleware())
		{
			protected.GET("/tasks", getTasks)
			protected.POST("/tasks", createTask)
			protected.PUT("/tasks/:id/toggle", toggleTask)
			protected.DELETE("/tasks/:id", deleteTask)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server is running on port %s\n", port)
	router.Run(":" + port)
}

func runDemoMode() {
	fmt.Println("Running in Demo Mode - No Firebase backend required!")
	fmt.Println("Use the frontend-only approach with Firebase directly from the React app.")
	fmt.Println("")
	fmt.Println("To use the backend with Firebase:")
	fmt.Println("1. Go to Firebase Console → Project Settings → Service Accounts")
	fmt.Println("2. Generate a new private key and download the JSON file")
	fmt.Println("3. Place it as 'firebase-service-account.json' in the backend directory")
	fmt.Println("4. Set FIREBASE_PROJECT_ID in the .env file")
	fmt.Println("")
	fmt.Println("For now, use the frontend at: cd frontend && npm start")
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowedOrigins := map[string]bool{
			"http://localhost:3000": true,
			"http://localhost:3001": true,
		}

		if allowedOrigins[origin] {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		}

		c.Writer.Header().Set("Vary", "Origin")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing or invalid authorization token"})
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

		session, err := findSessionByToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session expired or invalid"})
			return
		}

		c.Set("session", session)
		c.Next()
	}
}

func ensureDefaultUser() error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("DEFAULT_LOGIN_EMAIL")))
	if email == "" {
		email = "demo@todo.app"
	}

	password := os.Getenv("DEFAULT_LOGIN_PASSWORD")
	if password == "" {
		password = "password123"
	}

	name := strings.TrimSpace(os.Getenv("DEFAULT_LOGIN_NAME"))
	if name == "" {
		name = "Demo User"
	}

	// Check if user already exists
	iter := firestoreClient.Collection("users").Where("email", "==", email).Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err == nil && doc != nil {
		return nil // User already exists
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	userID := generateID()
	user := User{
		ID:           userID,
		Name:         name,
		Email:        email,
		PasswordHash: string(passwordHash),
		CreatedAt:    time.Now(),
	}

	_, err = firestoreClient.Collection("users").Doc(userID).Set(ctx, user)
	return err
}

func login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": humanizeValidationError(err)})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	// Find user by email
	iter := firestoreClient.Collection("users").Where("email", "==", email).Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	var user User
	if err := doc.DataTo(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not read user data"})
		return
	}
	user.ID = doc.Ref.ID

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	token, err := generateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create session"})
		return
	}

	session, err := createSession(user, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":    session.UserID,
			"name":  session.Name,
			"email": session.Email,
		},
	})
}

func register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": humanizeValidationError(err)})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	name := strings.TrimSpace(req.Name)

	// Check if user already exists
	iter := firestoreClient.Collection("users").Where("email", "==", email).Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err == nil && doc != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "An account with that email already exists"})
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create account"})
		return
	}

	userID := generateID()
	user := User{
		ID:           userID,
		Name:         name,
		Email:        email,
		PasswordHash: string(passwordHash),
		CreatedAt:    time.Now(),
	}

	_, err = firestoreClient.Collection("users").Doc(userID).Set(ctx, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	token, err := generateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create session"})
		return
	}

	session, err := createSession(user, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create session"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"token": token,
		"user": gin.H{
			"id":    session.UserID,
			"name":  session.Name,
			"email": session.Email,
		},
	})
}

func getCurrentUser(c *gin.Context) {
	session := c.MustGet("session").(Session)
	c.JSON(http.StatusOK, gin.H{
		"id":    session.UserID,
		"name":  session.Name,
		"email": session.Email,
	})
}

func logout(c *gin.Context) {
	session := c.MustGet("session").(Session)

	_, err := firestoreClient.Collection("sessions").Doc(session.ID).Delete(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not log out"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func generateID() string {
	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		// Fallback to timestamp-based ID
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(idBytes)
}

func generateToken() (string, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(tokenBytes), nil
}

func ensureSessionIndexes() error {
	// Firestore handles indexing automatically
	return nil
}

func createSession(user User, token string) (Session, error) {
	sessionID := generateID()
	session := Session{
		ID:        sessionID,
		Token:     token,
		UserID:    user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(sessionDuration),
	}

	sessionMu.Lock()
	defer sessionMu.Unlock()

	_, err := firestoreClient.Collection("sessions").Doc(sessionID).Set(ctx, session)
	if err != nil {
		return Session{}, err
	}

	return session, nil
}

func findSessionByToken(token string) (Session, error) {
	sessionMu.RLock()
	defer sessionMu.RUnlock()

	iter := firestoreClient.Collection("sessions").Where("token", "==", token).Where("expiresAt", ">", time.Now()).Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err != nil {
		return Session{}, err
	}

	var session Session
	if err := doc.DataTo(&session); err != nil {
		return Session{}, err
	}
	session.ID = doc.Ref.ID

	return session, nil
}

func getTasks(c *gin.Context) {
	var tasks []Task
	session := c.MustGet("session").(Session)

	iter := firestoreClient.Collection("tasks").Where("userId", "==", session.UserID).OrderBy("createdAt", firestore.Desc).Documents(ctx)
	defer iter.Stop()

	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var task Task
		if err := doc.DataTo(&task); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		task.ID = doc.Ref.ID
		tasks = append(tasks, task)
	}

	if tasks == nil {
		tasks = []Task{}
	}

	c.JSON(http.StatusOK, tasks)
}

func createTask(c *gin.Context) {
	var req TaskRequest
	session := c.MustGet("session").(Session)

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": humanizeValidationError(err)})
		return
	}

	now := time.Now()
	taskID := generateID()
	newTask := Task{
		ID:        taskID,
		UserID:    session.UserID,
		Title:     req.Title,
		Completed: false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	_, err := firestoreClient.Collection("tasks").Doc(taskID).Set(ctx, newTask)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, newTask)
}

func toggleTask(c *gin.Context) {
	id := c.Param("id")
	session := c.MustGet("session").(Session)

	doc, err := firestoreClient.Collection("tasks").Doc(id).Get(ctx)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	var task Task
	if err := doc.DataTo(&task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not read task data"})
		return
	}
	task.ID = doc.Ref.ID

	// Check if task belongs to user
	if task.UserID != session.UserID {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	now := time.Now()
	updates := []firestore.Update{
		{Path: "completed", Value: !task.Completed},
		{Path: "updatedAt", Value: now},
	}

	_, err = firestoreClient.Collection("tasks").Doc(id).Update(ctx, updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	task.Completed = !task.Completed
	task.UpdatedAt = now

	c.JSON(http.StatusOK, task)
}

func deleteTask(c *gin.Context) {
	id := c.Param("id")
	session := c.MustGet("session").(Session)

	// First check if the task exists and belongs to the user
	doc, err := firestoreClient.Collection("tasks").Doc(id).Get(ctx)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	var task Task
	if err := doc.DataTo(&task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not read task data"})
		return
	}

	// Check if task belongs to user
	if task.UserID != session.UserID {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	_, err = firestoreClient.Collection("tasks").Doc(id).Delete(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

func humanizeValidationError(err error) string {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return err.Error()
	}

	for _, validationError := range validationErrors {
		switch validationError.Field() {
		case "Name":
			return "Please enter your name."
		case "Email":
			if validationError.Tag() == "email" {
				return "Please enter a valid email address."
			}
			return "Please enter your email address."
		case "Password":
			if validationError.Tag() == "min" {
				return "Password must be at least 6 characters long."
			}
			return "Please enter your password."
		case "Title":
			return "Please enter a task title."
		}
	}

	return "Please check your input and try again."
}
