package controllers

import (
	"crud-go-gin/models"
	"crud-go-gin/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PostController struct {
	postService *services.PostService
}

// NewPostController tạo instance mới của PostController
func NewPostController() *PostController {
	return &PostController{
		postService: services.NewPostService(),
	}
}

// GetPosts godoc
// @Summary      Get all posts
// @Description  Get list of posts with pagination
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        page   query      int  false  "Page number (default: 1)"
// @Param        limit  query      int  false  "Limit per page (default: 10)"
// @Success      200  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/posts [get]
func (c *PostController) GetPosts(ctx *gin.Context) {
	// Parse query parameters cho phân trang
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	posts, err := c.postService.GetAllPosts(page, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get posts",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": posts,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
		},
	})
}

// GetPost godoc
// @Summary      Get post by ID
// @Description  Get post details by ID
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Post ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Router       /api/posts/{id} [get]
func (c *PostController) GetPost(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid post ID",
		})
		return
	}

	post, err := c.postService.GetPostByID(uint(id))
	if err != nil {
		if err.Error() == "post not found" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "Post not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get post",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": post,
	})
}

// CreatePost godoc
// @Summary      Create new post
// @Description  Create a new blog post
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        post  body      models.PostCreateRequest  true  "Post data"
// @Success      201  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Router       /api/posts [post]
func (c *PostController) CreatePost(ctx *gin.Context) {
	var req models.PostCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid input data",
			"message": err.Error(),
		})
		return
	}

	post, err := c.postService.CreatePost(req)
	if err != nil {
		if err.Error() == "user not found" {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "User not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create post",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Post created successfully",
		"data":    post,
	})
}

// UpdatePost godoc
// @Summary      Update post
// @Description  Update post information
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        id    path      int                       true  "Post ID"
// @Param        post  body      models.PostUpdateRequest  true  "Post data"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Router       /api/posts/{id} [put]
func (c *PostController) UpdatePost(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid post ID",
		})
		return
	}

	var req models.PostUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid input data",
			"message": err.Error(),
		})
		return
	}

	post, err := c.postService.UpdatePost(uint(id), req)
	if err != nil {
		if err.Error() == "post not found" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "Post not found",
			})
			return
		}
		if err.Error() == "user not found" {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "User not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to update post",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Post updated successfully",
		"data":    post,
	})
}

// DeletePost godoc
// @Summary      Delete post
// @Description  Delete post by ID
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Post ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Router       /api/posts/{id} [delete]
func (c *PostController) DeletePost(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid post ID",
		})
		return
	}

	err = c.postService.DeletePost(uint(id))
	if err != nil {
		if err.Error() == "post not found" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "Post not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to delete post",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Post deleted successfully",
	})
}

// GetPostsByUser godoc
// @Summary      Get posts by user ID
// @Description  Get all posts by a specific user
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        id  path      int  true   "User ID"
// @Param        page     query     int  false  "Page number (default: 1)"
// @Param        limit    query     int  false  "Limit per page (default: 10)"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/users/{id}/posts [get]
func (c *PostController) GetPostsByUser(ctx *gin.Context) {
	userIDParam := ctx.Param("id")
	userID, err := strconv.ParseUint(userIDParam, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	// Parse query parameters cho phân trang
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	posts, err := c.postService.GetPostsByUserID(uint(userID), page, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get posts",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": posts,
		"pagination": gin.H{
			"page":    page,
			"limit":   limit,
			"user_id": userID,
		},
	})
}
