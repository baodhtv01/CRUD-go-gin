package services

import (
	"crud-go-gin/config"
	"crud-go-gin/models"
	"errors"

	"gorm.io/gorm"
)

type PostService struct {
	db *gorm.DB
}

// NewPostService tạo instance mới của PostService
func NewPostService() *PostService {
	return &PostService{
		db: config.GetDB(),
	}
}

// GetAllPosts lấy tất cả posts (với phân trang và preload user)
func (s *PostService) GetAllPosts(page, limit int) ([]models.PostResponse, error) {
	var posts []models.Post
	offset := (page - 1) * limit

	if err := s.db.Preload("User").Offset(offset).Limit(limit).Find(&posts).Error; err != nil {
		return nil, err
	}

	// Convert to response format
	var postResponses []models.PostResponse
	for _, post := range posts {
		postResponse := models.PostResponse{
			ID:        post.ID,
			Title:     post.Title,
			Content:   post.Content,
			UserID:    post.UserID,
			CreatedAt: post.CreatedAt,
			UpdatedAt: post.UpdatedAt,
		}

		// Thêm thông tin user nếu có
		if post.User.ID != 0 {
			postResponse.User = models.UserResponse{
				ID:        post.User.ID,
				Name:      post.User.Name,
				Email:     post.User.Email,
				CreatedAt: post.User.CreatedAt,
				UpdatedAt: post.User.UpdatedAt,
			}
		}

		postResponses = append(postResponses, postResponse)
	}

	return postResponses, nil
}

// GetPostByID lấy post theo ID
func (s *PostService) GetPostByID(id uint) (*models.PostResponse, error) {
	var post models.Post
	if err := s.db.Preload("User").First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("post not found")
		}
		return nil, err
	}

	postResponse := &models.PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		UserID:    post.UserID,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
	}

	// Thêm thông tin user nếu có
	if post.User.ID != 0 {
		postResponse.User = models.UserResponse{
			ID:        post.User.ID,
			Name:      post.User.Name,
			Email:     post.User.Email,
			CreatedAt: post.User.CreatedAt,
			UpdatedAt: post.User.UpdatedAt,
		}
	}

	return postResponse, nil
}

// CreatePost tạo post mới
func (s *PostService) CreatePost(req models.PostCreateRequest) (*models.PostResponse, error) {
	// Kiểm tra user có tồn tại không
	var user models.User
	if err := s.db.First(&user, req.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	post := models.Post{
		Title:   req.Title,
		Content: req.Content,
		UserID:  req.UserID,
	}

	if err := s.db.Create(&post).Error; err != nil {
		return nil, err
	}

	postResponse := &models.PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		UserID:    post.UserID,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
		User: models.UserResponse{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	}

	return postResponse, nil
}

// UpdatePost cập nhật post
func (s *PostService) UpdatePost(id uint, req models.PostUpdateRequest) (*models.PostResponse, error) {
	var post models.Post
	if err := s.db.First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("post not found")
		}
		return nil, err
	}

	// Cập nhật các field có giá trị
	if req.Title != "" {
		post.Title = req.Title
	}
	if req.Content != "" {
		post.Content = req.Content
	}
	if req.UserID != 0 {
		// Kiểm tra user mới có tồn tại không
		var user models.User
		if err := s.db.First(&user, req.UserID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("user not found")
			}
			return nil, err
		}
		post.UserID = req.UserID
	}

	if err := s.db.Save(&post).Error; err != nil {
		return nil, err
	}

	// Reload post với user info
	if err := s.db.Preload("User").First(&post, id).Error; err != nil {
		return nil, err
	}

	postResponse := &models.PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		UserID:    post.UserID,
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
	}

	// Thêm thông tin user
	if post.User.ID != 0 {
		postResponse.User = models.UserResponse{
			ID:        post.User.ID,
			Name:      post.User.Name,
			Email:     post.User.Email,
			CreatedAt: post.User.CreatedAt,
			UpdatedAt: post.User.UpdatedAt,
		}
	}

	return postResponse, nil
}

// DeletePost xóa post
func (s *PostService) DeletePost(id uint) error {
	var post models.Post
	if err := s.db.First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("post not found")
		}
		return err
	}

	// Soft delete
	return s.db.Delete(&post).Error
}

// GetPostsByUserID lấy tất cả posts của một user
func (s *PostService) GetPostsByUserID(userID uint, page, limit int) ([]models.PostResponse, error) {
	var posts []models.Post
	offset := (page - 1) * limit

	if err := s.db.Preload("User").Where("user_id = ?", userID).Offset(offset).Limit(limit).Find(&posts).Error; err != nil {
		return nil, err
	}

	// Convert to response format
	var postResponses []models.PostResponse
	for _, post := range posts {
		postResponse := models.PostResponse{
			ID:        post.ID,
			Title:     post.Title,
			Content:   post.Content,
			UserID:    post.UserID,
			CreatedAt: post.CreatedAt,
			UpdatedAt: post.UpdatedAt,
		}

		// Thêm thông tin user nếu có
		if post.User.ID != 0 {
			postResponse.User = models.UserResponse{
				ID:        post.User.ID,
				Name:      post.User.Name,
				Email:     post.User.Email,
				CreatedAt: post.User.CreatedAt,
				UpdatedAt: post.User.UpdatedAt,
			}
		}

		postResponses = append(postResponses, postResponse)
	}

	return postResponses, nil
}
