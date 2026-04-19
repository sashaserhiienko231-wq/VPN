package services

import (
	"fmt"
	"vpn-backend/internal/models"

	"gorm.io/gorm"
)

type UserService struct {
	db         *gorm.DB
	authService *AuthService
}

func NewUserService(db *gorm.DB, authService *AuthService) *UserService {
	return &UserService{
		db:         db,
		authService: authService,
	}
}

type UpdateProfileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

func (s *UserService) GetProfile(userID uint) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Clear sensitive data
	user.Password = ""
	return &user, nil
}

func (s *UserService) UpdateProfile(userID uint, req UpdateProfileRequest) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Update fields
	user.FirstName = req.FirstName
	user.LastName = req.LastName

	if err := s.db.Save(&user).Error; err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	// Clear sensitive data
	user.Password = ""
	return &user, nil
}

func (s *UserService) ChangePassword(userID uint, req ChangePasswordRequest) error {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// Verify old password
	if err := s.authService.verifyPassword(user.Password, req.OldPassword); err != nil {
		return fmt.Errorf("invalid old password")
	}

	// Hash new password
	hashedPassword, err := s.authService.hashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	// Update password
	user.Password = hashedPassword
	if err := s.db.Save(&user).Error; err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Invalidate all sessions for this user
	if err := s.db.Model(&models.Session{}).
		Where("user_id = ?", userID).
		Update("is_active", false).Error; err != nil {
		return fmt.Errorf("failed to invalidate sessions: %w", err)
	}

	return nil
}

func (s *UserService) GetUsageStats(userID uint) (map[string]interface{}, error) {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Get active connections
	var activeConnections int64
	s.db.Model(&models.Connection{}).
		Where("user_id = ? AND is_active = ?", userID, true).
		Count(&activeConnections)

	// Get total connections this month
	var totalConnections int64
	s.db.Model(&models.Connection{}).
		Where("user_id = ? AND created_at >= date_trunc('month', CURRENT_DATE)", userID).
		Count(&totalConnections)

	usagePercentage := float64(user.DataUsed) / float64(user.DataLimit) * 100

	return map[string]interface{}{
		"data_limit":          user.DataLimit,
		"data_used":           user.DataUsed,
		"data_remaining":      user.DataLimit - user.DataUsed,
		"usage_percentage":    usagePercentage,
		"is_premium":          user.IsPremium,
		"active_connections":  activeConnections,
		"total_connections":   totalConnections,
	}, nil
}

func (s *UserService) DeleteAccount(userID uint) error {
	// Start transaction
	tx := s.db.Begin()

	// Delete user's VPN configurations
	if err := tx.Where("user_id = ?", userID).Delete(&models.VPNConfiguration{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete VPN configurations: %w", err)
	}

	// Delete user's connections
	if err := tx.Where("user_id = ?", userID).Delete(&models.Connection{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete connections: %w", err)
	}

	// Delete user's sessions
	if err := tx.Where("user_id = ?", userID).Delete(&models.Session{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete sessions: %w", err)
	}

	// Delete user
	if err := tx.Delete(&models.User{}, userID).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete user: %w", err)
	}

	// Commit transaction
	return tx.Commit().Error
}
