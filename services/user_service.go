package services

import (
	"crud-go-gin/config"
	"crud-go-gin/models"
	"errors"

	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

// NewUserService tạo instance mới của UserService
func NewUserService() *UserService {
	return &UserService{
		db: config.GetDB(),
	}
}

// GetAllUsers lấy tất cả users (với phân trang)
func (s *UserService) GetAllUsers(page, limit int) ([]models.UserResponse, error) {
	var users []models.User
	offset := (page - 1) * limit

	if err := s.db.Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, err
	}

	// Convert to response format (không bao gồm password)
	var userResponses []models.UserResponse
	for _, user := range users {
		userResponses = append(userResponses, models.UserResponse{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		})
	}

	return userResponses, nil
}

// GetUserByID lấy user theo ID
func (s *UserService) GetUserByID(id uint) (*models.UserResponse, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	userResponse := &models.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	return userResponse, nil
}

// CreateUser tạo user mới
func (s *UserService) CreateUser(req models.UserCreateRequest) (*models.UserResponse, error) {
	// Kiểm tra email đã tồn tại chưa
	var existingUser models.User
	if err := s.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return nil, errors.New("email already exists")
	}

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password, // Trong thực tế cần hash password
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	userResponse := &models.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	return userResponse, nil
}

// UpdateUser cập nhật user
func (s *UserService) UpdateUser(id uint, req models.UserUpdateRequest) (*models.UserResponse, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	// Cập nhật các field có giá trị
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		// Kiểm tra email mới có trùng không
		var existingUser models.User
		if err := s.db.Where("email = ? AND id != ?", req.Email, id).First(&existingUser).Error; err == nil {
			return nil, errors.New("email already exists")
		}
		user.Email = req.Email
	}
	if req.Password != "" {
		user.Password = req.Password // Trong thực tế cần hash password
	}

	if err := s.db.Save(&user).Error; err != nil {
		return nil, err
	}

	userResponse := &models.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	return userResponse, nil
}

// DeleteUser xóa user
func (s *UserService) DeleteUser(id uint) error {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}

	// Soft delete
	return s.db.Delete(&user).Error
}
