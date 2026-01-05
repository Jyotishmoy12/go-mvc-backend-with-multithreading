package repositories

import (
	"context"
	"go-mvc-backend/src/config"
	"go-mvc-backend/src/models"

	"go.mongodb.org/mongo-driver/bson"
)

type UserRepository struct{}

func (r *UserRepository) FindAll(ctx context.Context) ([]models.User, error) {
	db := config.GetDB()
	cursor, err := db.Collection("users").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	var users []models.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}
	return users, nil
}
