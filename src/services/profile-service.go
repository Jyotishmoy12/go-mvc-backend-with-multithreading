package services

import (
	"go-mvc-backend/src/models"
	"log"
	"time"
)

func enrichProfile(user models.User) {
	time.Sleep(30 * time.Millisecond)
	log.Printf("Profile enriched for user:%s", user.Email)
}
