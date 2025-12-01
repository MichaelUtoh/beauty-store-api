package handlers

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/michaelutoh/beauty-store-api/internal/models"
	"github.com/michaelutoh/beauty-store-api/internal/services"
	"github.com/michaelutoh/beauty-store-api/internal/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ProductHandler struct {
	db *mongo.Database
}

func NewProductHandler(db *mongo.Database) *ProductHandler {
	return &ProductHandler{db: db}
}

func (h *ProductHandler) GetProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	skip := (page - 1) * limit

	filter := bson.M{"is_active": true}

	// Category filter
	if categoryID := c.Query("category"); categoryID != "" {
		objID, _ := primitive.ObjectIDFromHex(categoryID)
		filter["category_id"] = objID
	}

	// Search filter
	if search := c.Query("search"); search != "" {
		filter["$text"] = bson.M{"$search": search}
	}

	// Skin type filter
	if skinType := c.Query("skin_type"); skinType != "" {
		filter["skin_types"] = skinType
	}

	collection := h.db.Collection("products")
	opts := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := collection.Find(context.Background(), filter, opts)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch products")
		return
	}
	defer cursor.Close(context.Background())

	var products []models.Product
	if err = cursor.All(context.Background(), &products); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to decode products")
		return
	}

	total, _ := collection.CountDocuments(context.Background(), filter)

	utils.SuccessResponse(c, http.StatusOK, "Products retrieved successfully", gin.H{
		"products": products,
		"page":     page,
		"limit":    limit,
		"total":    total,
	})
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	id := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid product ID")
		return
	}

	collection := h.db.Collection("products")
	var product models.Product
	err = collection.FindOne(context.Background(), bson.M{"_id": objID}).Decode(&product)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found")
		return
	}

	// Increment view count
	collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objID},
		bson.M{"$inc": bson.M{"view_count": 1}},
	)

	utils.SuccessResponse(c, http.StatusOK, "Product retrieved successfully", product)
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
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

	userIDInterface, exists := c.Get("user_id")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	userID, ok := userIDInterface.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Invalid user ID type")
		return
	}

	if userRole != "ADMIN" {
		utils.ErrorResponse(c, http.StatusForbidden, "Only admins can perform this action")
		return
	}

	var product models.Product

	// Bind incoming JSON
	if err := c.ShouldBindJSON(&product); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Initialize IDs and timestamps
	product.ID = uuid.New().String()
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()
	product.IsActive = true
	product.ViewCount = 0
	product.SalesCount = 0
	product.ReviewCount = 0
	product.User = userID

	collection := h.db.Collection("products")
	_, err := collection.InsertOne(context.Background(), product)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create product")
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Product created successfully", product)
}

// UploadProductImages godoc
// @Summary Upload images for a product
// @Description Upload one or multiple images for a product to AWS S3
// @Tags products
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Product ID"
// @Param images formData file true "Product images (can select multiple)"
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=models.Product}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /products/{id}/images [post]
func (h *ProductHandler) UploadProductImages(c *gin.Context) {
	// Check authentication and role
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

	// Get product ID from URL
	productID := c.Param("id")
	if productID == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Product ID is required")
		return
	}

	// Parse multipart form
	form, err := c.MultipartForm()
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to parse form: "+err.Error())
		return
	}

	files := form.File["images"]
	if len(files) == 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "At least one image is required")
		return
	}

	// Validate file count (max 5 images)
	if len(files) > 5 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Maximum 5 images allowed")
		return
	}

	// Initialize S3 service
	s3Service := services.NewS3Service()

	var uploadedURLs []string

	// Upload each file
	for _, file := range files {
		// Validate file
		if err := validateImageFile(file); err != nil {
			// Clean up already uploaded files
			if len(uploadedURLs) > 0 {
				s3Service.DeleteFiles(uploadedURLs)
			}
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
			return
		}

		// Upload to S3
		fileURL, err := s3Service.UploadFile(file, "products")
		if err != nil {
			// Clean up already uploaded files
			if len(uploadedURLs) > 0 {
				s3Service.DeleteFiles(uploadedURLs)
			}
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to upload image: "+err.Error())
			return
		}

		uploadedURLs = append(uploadedURLs, fileURL)
	}

	// Update product with new image URLs
	collection := h.db.Collection("products")

	// Get existing product
	var product models.Product
	err = collection.FindOne(
		context.Background(),
		bson.M{"_id": productID},
	).Decode(&product)

	if err != nil {
		// Clean up uploaded files
		s3Service.DeleteFiles(uploadedURLs)
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found")
		return
	}

	// Append new URLs to existing images
	product.Images = append(product.Images, uploadedURLs...)
	product.UpdatedAt = time.Now()

	// Set thumbnail if not exists
	if product.Thumbnail == "" && len(product.Images) > 0 {
		product.Thumbnail = product.Images[0]
	}

	// Update product in database
	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": productID},
		bson.M{
			"$set": bson.M{
				"images":     product.Images,
				"thumbnail":  product.Thumbnail,
				"updated_at": product.UpdatedAt,
			},
		},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update product")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Images uploaded successfully", gin.H{
		"product_id":    product.ID,
		"uploaded_urls": uploadedURLs,
		"total_images":  len(product.Images),
	})
}

// DeleteProductImage godoc
// @Summary Delete a product image
// @Description Delete a specific image from a product
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param image_url body string true "Image URL to delete"
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /products/{id}/images [delete]
func (h *ProductHandler) DeleteProductImage(c *gin.Context) {
	// Check authentication and role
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

	productID := c.Param("id")

	var req struct {
		ImageURL string `json:"image_url" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Image URL is required")
		return
	}

	// Get product
	collection := h.db.Collection("products")
	var product models.Product
	err := collection.FindOne(
		context.Background(),
		bson.M{"_id": productID},
	).Decode(&product)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found")
		return
	}

	// Check if image exists in product
	imageIndex := -1
	for i, img := range product.Images {
		if img == req.ImageURL {
			imageIndex = i
			break
		}
	}

	if imageIndex == -1 {
		utils.ErrorResponse(c, http.StatusNotFound, "Image not found in product")
		return
	}

	// Delete from S3
	s3Service := services.NewS3Service()
	if err := s3Service.DeleteFile(req.ImageURL); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete image from storage")
		return
	}

	// Remove from array
	product.Images = append(product.Images[:imageIndex], product.Images[imageIndex+1:]...)

	// Update thumbnail if it was deleted
	if product.Thumbnail == req.ImageURL {
		if len(product.Images) > 0 {
			product.Thumbnail = product.Images[0]
		} else {
			product.Thumbnail = ""
		}
	}

	product.UpdatedAt = time.Now()

	// Update product
	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": productID},
		bson.M{
			"$set": bson.M{
				"images":     product.Images,
				"thumbnail":  product.Thumbnail,
				"updated_at": product.UpdatedAt,
			},
		},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update product")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Image deleted successfully", gin.H{
		"remaining_images": len(product.Images),
	})
}

// Helper function to validate image files
func validateImageFile(file *multipart.FileHeader) error {
	// Check file size (max 5MB)
	maxSize := int64(5 * 1024 * 1024)
	if file.Size > maxSize {
		return fmt.Errorf("file size exceeds 5MB limit")
	}

	// Check file type
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/webp": true,
	}

	// Open file to check content type
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file")
	}
	defer src.Close()

	// Read first 512 bytes to detect content type
	buffer := make([]byte, 512)
	_, err = src.Read(buffer)
	if err != nil {
		return fmt.Errorf("failed to read file")
	}

	contentType := http.DetectContentType(buffer)
	if !allowedTypes[contentType] {
		return fmt.Errorf("invalid file type. Only JPEG, JPG, PNG, and WebP are allowed")
	}

	return nil
}
