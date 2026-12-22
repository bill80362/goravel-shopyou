package services

import (
	"context"
	"fmt"

	"github.com/goravel/framework/contracts/database/db"
)

type HealthService struct {
	database db.DB
}

func NewHealthService(database db.DB) *HealthService {
	return &HealthService{database: database}
}

func (r *HealthService) Check(ctx context.Context) error {
	var result int
	if err := r.database.WithContext(ctx).Select(&result, "SELECT 1"); err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	return nil
}
