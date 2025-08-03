package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	kafkautils "kafka-sorama-mailer/pkg/kafka"
	"kafka-sorama-mailer/pkg/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	UserTopic  = "user-created"
	ServerPort = ":8080"
)

type Server struct {
	producer *kafkautils.Producer
}

func NewServer() (*Server, error) {
	producer, err := kafkautils.NewProducer()
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	return &Server{producer: producer}, nil
}

func (s *Server) createUserHandler(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	userID := uuid.New().String()

	userEvent := &models.UserCreatedEvent{
		UserID:    userID,
		Email:     req.Email,
		Name:      req.Name,
		CreatedAt: time.Now(),
	}

	eventData, err := userEvent.ToJSON()
	if err != nil {
		log.Printf("Failed to marshal user event: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to process user creation",
		})
		return
	}

	err = s.producer.PublishMessage(UserTopic, userID, eventData)
	if err != nil {
		log.Printf("Failed to publish message to Kafka: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to publish user creation event",
		})
		return
	}

	response := models.CreateUserResponse{
		UserID:  userID,
		Message: fmt.Sprintf("User %s created successfully", req.Name),
	}

	log.Printf("User created successfully: ID=%s, Email=%s, Name=%s", userID, req.Email, req.Name)
	c.JSON(http.StatusCreated, response)
}

func (s *Server) Close() {
	if s.producer != nil {
		s.producer.Close()
	}
}

func main() {
	server, err := NewServer()
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}
	defer server.Close()

	router := gin.Default()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.POST("/user/create", server.createUserHandler)

	if err := router.Run(ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
