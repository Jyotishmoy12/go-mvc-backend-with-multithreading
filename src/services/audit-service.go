package services

import (
	"context"
	"go-mvc-backend/src/config"
	"go-mvc-backend/src/models"
	"log"
	"time"
)

// writeAudiLog writes an audit log for the given user
// It inserts a record into the "audit_logs" collection with the user_id, action and time
// If the insertion fails, it logs an error message and returns
// If the insertion succeeds, it logs a success message with the user's email address
func writeAuditLog(user models.User) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	db := config.GetDB()

	_, err := db.Collection("audit_logs").InsertOne(ctx, map[string]interface{}{
		"user_id": user.ID,
		"action":  "USER_FETCHED",
		"time":    time.Now(),
	})
	if err != nil {
		log.Println("Audit log failed", err)
		return
	}
	log.Printf("Audit log written for user:%s", user.Email)
}
