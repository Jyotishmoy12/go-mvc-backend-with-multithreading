package services

import (
	"context"

	"go-mvc-backend/src/models"
	"go-mvc-backend/src/utils"
)

/*
=========================
USER SERVICE
=========================
*/

type UserService struct{}

/*
=========================
SEQUENTIAL PROCESSING
=========================
*/

func (s *UserService) ProcessSequential(users []models.User) {
	for _, user := range users {
		generateAnalytics(user)
		writeAuditLog(user)
		enrichProfile(user)
	}
}

/*
=========================
CONCURRENT PROCESSING
=========================
*/

func (s *UserService) ProcessUsersConcurrent(
	ctx context.Context,
	users []models.User,
) {
	// bounded worker pool (tunable)
	pool := utils.NewWorkerPool(10)
	defer pool.Close()

	for _, user := range users {
		u := user // capture loop variable correctly

		pool.Submit(func() {
			select {
			case <-ctx.Done():
				return
			default:
				generateAnalytics(u)
				writeAuditLog(u)
				enrichProfile(u)
			}
		})
	}

	pool.Wait()
}
