package services

import (
	"go-mvc-backend/src/models"
	"log"
	"time"
)

// generateAnalytics generates analytics for the given user
// It sleeps for 20 milliseconds and logs a success message with the user's name
func generateAnalytics(user models.User) {
	// generate analytics for user
	time.Sleep(20*time.Millisecond)
	log.Printf("Analytics generated for user:%s", user.Name)
}