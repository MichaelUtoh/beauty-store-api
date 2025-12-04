package handlers

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/michaelutoh/beauty-store-api/internal/helpers"
	"github.com/michaelutoh/beauty-store-api/internal/models"
	"github.com/michaelutoh/beauty-store-api/internal/services"
	"github.com/michaelutoh/beauty-store-api/internal/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CategoryHandler struct {
	db *mongo.Database
}

func NewCategoryHandler(db *mongo.Database) *CategoryHandler {
	return &CategoryHandler{db: db}
}

func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	// Check authentication and admin role
	userRoleInterface, exists := c.Get("role")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	userRole, ok := userRoleInterface.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user role type")
		return
	}

	if userRole != "ADMIN" {
		utils.ErrorResponse(c, http.StatusForbidden, "Only admins can perform this action")
		return
	}

	// Get form values
	name := c.PostForm("name")
	description := c.PostForm("description")
	icon := c.PostForm("icon")
	orderStr := c.DefaultPostForm("order", "0")
	parentID := c.PostForm("parent_id")

	// Validate required fields
	if name == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Category name is required")
		return
	}

	// Parse order number
	order, err := strconv.Atoi(orderStr)
	if err != nil {
		order = 0
	}

	// Get and validate image file
	file, err := c.FormFile("image")
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Category image is required")
		return
	}

	// Validate image file
	if err := helpers.ValidateImageFile(file); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Check if category name already exists
	collection := h.db.Collection("categories")
	count, _ := collection.CountDocuments(
		context.Background(),
		bson.M{"name": bson.M{"$regex": "^" + name + "$", "$options": "i"}},
	)
	if count > 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Category name already exists")
		return
	}

	// Upload image to S3
	s3Service := services.NewS3Service()
	fileURL, err := s3Service.UploadFile(file, "categories")
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to upload image: "+err.Error())
		return
	}

	// Generate slug from name
	slug := generateSlug(name)

	// Create category object
	category := models.Category{
		ID:          uuid.New().String(),
		Name:        name,
		Slug:        slug,
		Description: description,
		Image:       fileURL,
		Icon:        icon,
		Order:       order,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Set parent ID if provided
	if parentID != "" {
		category.ParentID = &parentID
	}

	// Insert category into database
	_, err = collection.InsertOne(context.Background(), category)
	if err != nil {
		// If database insert fails, delete uploaded image
		_ = s3Service.DeleteFile(fileURL)
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create category")
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Category created successfully", category)
}

func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	// Check authentication and admin role
	userRoleInterface, exists := c.Get("role")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	userRole, ok := userRoleInterface.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user role type")
		return
	}

	if userRole != "ADMIN" {
		utils.ErrorResponse(c, http.StatusForbidden, "Only admins can perform this action")
		return
	}

	categoryID := c.Param("id")

	// Get existing category
	collection := h.db.Collection("categories")
	var category models.Category
	err := collection.FindOne(
		context.Background(),
		bson.M{"_id": categoryID},
	).Decode(&category)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Category not found")
		return
	}

	// Build update document
	updateDoc := bson.M{}

	// Get form values and update if provided
	if name := c.PostForm("name"); name != "" {
		updateDoc["name"] = name
		updateDoc["slug"] = generateSlug(name)
	}
	if description := c.PostForm("description"); description != "" {
		updateDoc["description"] = description
	}
	if icon := c.PostForm("icon"); icon != "" {
		updateDoc["icon"] = icon
	}
	if orderStr := c.PostForm("order"); orderStr != "" {
		if order, err := strconv.Atoi(orderStr); err == nil {
			updateDoc["order"] = order
		}
	}
	if isActiveStr := c.PostForm("is_active"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			updateDoc["is_active"] = isActive
		}
	}

	// Check if new image is provided
	file, err := c.FormFile("image")
	if err == nil {
		// Validate new image
		if err := helpers.ValidateImageFile(file); err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
			return
		}

		// Upload new image
		s3Service := services.NewS3Service()
		fileURL, err := s3Service.UploadFile(file, "categories")
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to upload image: "+err.Error())
			return
		}

		// Delete old image if it exists and is from S3
		if category.Image != "" && (strings.Contains(category.Image, ".s3.") || strings.Contains(category.Image, ".amazonaws.com")) {
			_ = s3Service.DeleteFile(category.Image)
		}

		updateDoc["image"] = fileURL
	}

	// If no fields to update
	if len(updateDoc) == 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "No fields to update")
		return
	}

	// Add updated timestamp
	updateDoc["updated_at"] = time.Now()

	// Update category
	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": categoryID},
		bson.M{"$set": updateDoc},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update category")
		return
	}

	// Fetch updated category
	err = collection.FindOne(
		context.Background(),
		bson.M{"_id": categoryID},
	).Decode(&category)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch updated category")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Category updated successfully", category)
}

func (h *CategoryHandler) GetCategories(c *gin.Context) {
	collection := h.db.Collection("categories")

	// Build filter
	filter := bson.M{}

	// Filter by active status
	if activeOnly := c.Query("active_only"); activeOnly == "true" {
		filter["is_active"] = true
	}

	// Filter by parent ID
	if parentID := c.Query("parent_id"); parentID != "" {
		filter["parent_id"] = parentID
	} else if c.Query("root_only") == "true" {
		// Get only root categories (no parent)
		filter["parent_id"] = bson.M{"$exists": false}
	}

	// Find categories sorted by order
	cursor, err := collection.Find(
		context.Background(),
		filter,
		options.Find().SetSort(bson.D{{Key: "order", Value: 1}, {Key: "name", Value: 1}}),
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch categories")
		return
	}
	defer cursor.Close(context.Background())

	var categories []models.Category
	if err = cursor.All(context.Background(), &categories); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to decode categories")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Categories retrieved successfully", categories)
}

func (h *CategoryHandler) GetCategory(c *gin.Context) {
	categoryID := c.Param("id")

	collection := h.db.Collection("categories")
	var category models.Category

	err := collection.FindOne(
		context.Background(),
		bson.M{"_id": categoryID},
	).Decode(&category)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Category not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Category retrieved successfully", category)
}

func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	// Check authentication and admin role
	userRoleInterface, exists := c.Get("role")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	userRole, ok := userRoleInterface.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user role type")
		return
	}

	if userRole != "ADMIN" {
		utils.ErrorResponse(c, http.StatusForbidden, "Only admins can perform this action")
		return
	}

	categoryID := c.Param("id")

	collection := h.db.Collection("categories")

	// Get category to delete image
	var category models.Category
	err := collection.FindOne(
		context.Background(),
		bson.M{"_id": categoryID},
	).Decode(&category)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Category not found")
		return
	}

	// Check if category has subcategories
	count, _ := collection.CountDocuments(
		context.Background(),
		bson.M{"parent_id": categoryID},
	)
	if count > 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Cannot delete category with subcategories")
		return
	}

	// Delete category
	_, err = collection.DeleteOne(
		context.Background(),
		bson.M{"_id": categoryID},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete category")
		return
	}

	// Delete image from S3
	if category.Image != "" && (strings.Contains(category.Image, ".s3.") || strings.Contains(category.Image, ".amazonaws.com")) {
		s3Service := services.NewS3Service()
		_ = s3Service.DeleteFile(category.Image)
	}

	utils.SuccessResponse(c, http.StatusOK, "Category deleted successfully", nil)
}

func generateSlug(name string) string {
	// Convert to lowercase
	slug := strings.ToLower(name)

	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")

	// Remove special characters
	reg := regexp.MustCompile("[^a-z0-9-]+")
	slug = reg.ReplaceAllString(slug, "")

	// Remove multiple consecutive hyphens
	reg = regexp.MustCompile("-+")
	slug = reg.ReplaceAllString(slug, "-")

	// Trim hyphens from start and end
	slug = strings.Trim(slug, "-")

	return slug
}
