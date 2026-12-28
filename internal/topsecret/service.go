package topsecret

import (
	"fmt"

	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/logger"
)

// Service provides panel-level business logic for managing TopSecret inbounds and core execution.
type Service struct{}

var defaultService = &Service{}

// GetService returns the global TopSecret service instance.
func GetService() *Service {
	return defaultService
}

// IsRunning reports whether the TopSecret core process is currently executing.
func (s *Service) IsRunning() bool {
	return GetManager().IsRunning()
}

// StartTopSecretInbound loads active local TopSecret inbounds from the database and starts the core process.
// If no active local TopSecret inbounds exist, any running core process is stopped cleanly.
func (s *Service) StartTopSecretInbound() error {
	db := database.GetDB()
	if db == nil {
		return fmt.Errorf("database is not initialized")
	}

	var inbounds []model.Inbound
	err := db.Model(&model.Inbound{}).
		Where("protocol = ? AND enable = ? AND node_id IS NULL", model.TopSecret, true).
		Order("id ASC").
		Find(&inbounds).Error
	if err != nil {
		return fmt.Errorf("fetch topsecret inbounds: %w", err)
	}

	if len(inbounds) == 0 {
		logger.Info("[TopSecretService] No active TopSecret inbounds found")
		return GetManager().Stop()
	}

	primary := &inbounds[0]
	return GetManager().StartInbound(primary)
}

// StopTopSecret stops the active TopSecret core process.
func (s *Service) StopTopSecret() error {
	return GetManager().Stop()
}

// RestartTopSecret reloads the active TopSecret inbound from the database and restarts the core process.
func (s *Service) RestartTopSecret() error {
	return s.StartTopSecretInbound()
}
