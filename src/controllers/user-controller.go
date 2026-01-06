package controllers

import (
	"context"
	"go-mvc-backend/src/repositories"
	"go-mvc-backend/src/services"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	repo    *repositories.UserRepository
	service *services.UserService
}

// NewUserController returns a new UserController with the given repository and service.
// It is used to construct a new UserController that can be used to process user requests.
// The repository is used to access the database and the service is used to process the users.
// The returned UserController can be used to call the ProcessUsersConcurrent method to process a list of users concurrently.
func NewUserController(
	repo *repositories.UserRepository,
	service *services.UserService,
) *UserController {
	return &UserController{repo: repo, service: service}
}

// GetUsers returns a list of users. It calls the FindAll method of the User
// Repository to get the list of users and then calls the ProcessUsersConcurrent
// method of the UserService to process the users concurrently. The
// request context is used to cancel the request if it takes longer
// than 10 seconds. The response includes the list of users and the
// time taken to process the users in milliseconds. If an error
// occurs, it returns an HTTP status code of 500 with a JSON response
// containing the error message.
func (c *UserController) GetUsers(ctx *gin.Context) {
	reqCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	users, err := c.repo.FindAll(reqCtx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	start := time.Now()
	c.service.ProcessUsersConcurrent(reqCtx, users)
	elapsed := time.Since(start)

	ctx.JSON(http.StatusOK, gin.H{
		"users": users,
		"time":  elapsed.Milliseconds(),
	})

}
