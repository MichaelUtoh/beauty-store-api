package handlers

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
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
)

type UserHandler struct {
	db *mongo.Database
}

func NewUserHandler(db *mongo.Database) *UserHandler {
	return &UserHandler{db: db}
}

// GetCurrentUser godoc
// @Summary Get current user profile
// @Description Get the profile of the currently authenticated user
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=models.User}
// @Failure 401 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /users/me [get]
func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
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

	// Fetch user from database
	collection := h.db.Collection("users")
	var user models.User

	err := collection.FindOne(
		context.Background(),
		bson.M{"_id": userID},
	).Decode(&user)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			utils.ErrorResponse(c, http.StatusNotFound, "User not found")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch user")
		return
	}

	// Return user without password
	utils.SuccessResponse(c, http.StatusOK, "User profile retrieved successfully", user)
}

// UpdateCurrentUser godoc
// @Summary Update current user profile
// @Description Update the profile of the currently authenticated user
// @Tags users
// @Accept json
// @Produce json
// @Param request body models.UpdateUserRequest true "Update user details"
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=models.User}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /users/me [put]
func (h *UserHandler) UpdateCurrentUser(c *gin.Context) {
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

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Build update document
	updateDoc := bson.M{
		"updated_at": time.Now(),
	}

	if req.FirstName != "" {
		updateDoc["first_name"] = req.FirstName
	}
	if req.LastName != "" {
		updateDoc["last_name"] = req.LastName
	}
	if req.PhoneNumber != "" {
		updateDoc["phone_number"] = req.PhoneNumber
	}
	// if req.Avatar != "" {
	// 	updateDoc["avatar"] = req.Avatar
	// }
	if req.SkinType != "" {
		updateDoc["skin_type"] = req.SkinType
	}
	if len(req.SkinConcerns) > 0 {
		updateDoc["skin_concerns"] = req.SkinConcerns
	}
	if req.ShadeMatch != "" {
		updateDoc["shade_match"] = req.ShadeMatch
	}

	// Update user
	collection := h.db.Collection("users")
	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"_id": userID},
		bson.M{"$set": updateDoc},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user")
		return
	}

	// Fetch updated user
	var user models.User
	err = collection.FindOne(
		context.Background(),
		bson.M{"_id": userID},
	).Decode(&user)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch updated user")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Profile updated successfully", user)
}

// UpdateAvatar godoc
// @Summary Update user avatar
// @Description Upload a new avatar image for the user
// @Tags users
// @Accept multipart/form-data
// @Produce json
// @Param image formData file true "Avatar image"
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=map[string]interface{}}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /users/me/avatar [post]
func (h *UserHandler) UpdateAvatar(c *gin.Context) {
	// Get authenticated user ID from context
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

	// Get the single file from form
	file, err := c.FormFile("image")
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Image is required")
		return
	}

	// Validate the image file
	if err := helpers.ValidateImageFile(file); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Get user from database to check if old avatar exists
	collection := h.db.Collection("users")
	var user models.User
	err = collection.FindOne(
		context.Background(),
		bson.M{"_id": userID},
	).Decode(&user)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found")
		return
	}

	// Initialize S3 service
	s3Service := services.NewS3Service()

	// Upload new avatar to S3
	fileURL, err := s3Service.UploadFile(file, "users/avatars")
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to upload image: "+err.Error())
		return
	}

	// Delete old avatar from S3 if it exists
	if user.Avatar != "" {
		// Only delete if it's an S3 URL (not a default avatar or external URL)
		if strings.Contains(user.Avatar, ".s3.") || strings.Contains(user.Avatar, ".amazonaws.com") {
			_ = s3Service.DeleteFile(user.Avatar) // Ignore error, new avatar already uploaded
		}
	}

	// Update user avatar in database
	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": userID},
		bson.M{
			"$set": bson.M{
				"avatar":     fileURL,
				"updated_at": time.Now(),
			},
		},
	)

	if err != nil {
		// If database update fails, delete the newly uploaded file
		_ = s3Service.DeleteFile(fileURL)
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user avatar")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Avatar uploaded successfully", gin.H{
		"user_id":    userID,
		"avatar_url": fileURL,
	})
}

// DeleteAvatar godoc
// @Summary Delete user avatar
// @Description Remove the current avatar and set to empty
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /users/me/avatar [delete]
func (h *UserHandler) DeleteAvatar(c *gin.Context) {
	// Get authenticated user ID from context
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

	// Get user from database
	collection := h.db.Collection("users")
	var user models.User
	err := collection.FindOne(
		context.Background(),
		bson.M{"_id": userID},
	).Decode(&user)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found")
		return
	}

	// Check if user has an avatar
	if user.Avatar == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "No avatar to delete")
		return
	}

	// Delete from S3 if it's an S3 URL
	if strings.Contains(user.Avatar, ".s3.") || strings.Contains(user.Avatar, ".amazonaws.com") {
		s3Service := services.NewS3Service()
		_ = s3Service.DeleteFile(user.Avatar) // Ignore error
	}

	// Update user to remove avatar
	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": userID},
		bson.M{
			"$set": bson.M{
				"avatar":     "",
				"updated_at": time.Now(),
			},
		},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete avatar")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Avatar deleted successfully", nil)
}

// UpdatePassword godoc
// @Summary Update user password
// @Description Update the password of the currently authenticated user
// @Tags users
// @Accept json
// @Produce json
// @Param request body models.UpdatePasswordRequest true "Password update details"
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /users/me/password [put]
func (h *UserHandler) UpdatePassword(c *gin.Context) {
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

	var req models.UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Fetch current user
	collection := h.db.Collection("users")
	var user models.User
	err := collection.FindOne(
		context.Background(),
		bson.M{"_id": userID},
	).Decode(&user)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found")
		return
	}

	// Verify current password
	if !utils.CheckPassword(req.CurrentPassword, user.Password) {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Current password is incorrect")
		return
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// Update password
	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": userID},
		bson.M{
			"$set": bson.M{
				"password":   hashedPassword,
				"updated_at": time.Now(),
			},
		},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update password")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Password updated successfully", nil)
}

// AddAddress godoc
// @Summary Add a new address
// @Description Add a new address to the current user's profile
// @Tags users
// @Accept json
// @Produce json
// @Param request body models.Address true "Address details"
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=models.User}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /users/me/addresses [post]
func (h *UserHandler) AddAddress(c *gin.Context) {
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

	var address models.Address
	if err := c.ShouldBindJSON(&address); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Generate ID for new address
	address.ID = uuid.New().String()

	// If this is set as default, unset other defaults
	collection := h.db.Collection("users")
	if address.IsDefault {
		_, err := collection.UpdateOne(
			context.Background(),
			bson.M{"_id": userID},
			bson.M{
				"$set": bson.M{
					"addresses.$[].is_default": false,
				},
			},
		)
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update addresses")
			return
		}
	}

	// Add new address
	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"_id": userID},
		bson.M{
			"$push": bson.M{"addresses": address},
			"$set":  bson.M{"updated_at": time.Now()},
		},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to add address")
		return
	}

	// Fetch updated user
	var user models.User
	err = collection.FindOne(
		context.Background(),
		bson.M{"_id": userID},
	).Decode(&user)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch updated user")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Address added successfully", user)
}

// UpdateAddress godoc
// @Summary Update an address
// @Description Update an existing address for the current user
// @Tags users
// @Accept json
// @Produce json
// @Param address_id path string true "Address ID"
// @Param request body models.Address true "Updated address details"
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=models.User}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /users/me/addresses/{address_id} [put]
func (h *UserHandler) UpdateAddress(c *gin.Context) {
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

	addressID := c.Param("address_id")

	var address models.Address
	if err := c.ShouldBindJSON(&address); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Keep the same ID
	address.ID = addressID

	collection := h.db.Collection("users")

	// If setting as default, unset other defaults first
	if address.IsDefault {
		_, err := collection.UpdateOne(
			context.Background(),
			bson.M{"_id": userID},
			bson.M{
				"$set": bson.M{
					"addresses.$[].is_default": false,
				},
			},
		)
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update addresses")
			return
		}
	}

	// Update the specific address
	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{
			"_id":           userID,
			"addresses._id": addressID,
		},
		bson.M{
			"$set": bson.M{
				"addresses.$": address,
				"updated_at":  time.Now(),
			},
		},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update address")
		return
	}

	// Fetch updated user
	var user models.User
	err = collection.FindOne(
		context.Background(),
		bson.M{"_id": userID},
	).Decode(&user)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch updated user")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Address updated successfully", user)
}

// DeleteAddress godoc
// @Summary Delete an address
// @Description Delete an address from the current user's profile
// @Tags users
// @Accept json
// @Produce json
// @Param address_id path string true "Address ID"
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /users/me/addresses/{address_id} [delete]
func (h *UserHandler) DeleteAddress(c *gin.Context) {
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

	addressID := c.Param("address_id")

	collection := h.db.Collection("users")
	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"_id": userID},
		bson.M{
			"$pull": bson.M{
				"addresses": bson.M{"_id": addressID},
			},
			"$set": bson.M{"updated_at": time.Now()},
		},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete address")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Address deleted successfully", nil)
}

// ToggleWishlist godoc
// @Summary Toggle product in wishlist
// @Description Add or remove a product from the user's wishlist
// @Tags users
// @Accept json
// @Produce json
// @Param product_id path string true "Product ID"
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /users/me/wishlist/{product_id} [post]
func (h *UserHandler) ToggleWishlist(c *gin.Context) {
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

	productID := c.Param("product_id")

	collection := h.db.Collection("users")

	// Check if product is already in wishlist
	var user models.User
	err := collection.FindOne(
		context.Background(),
		bson.M{"_id": userID},
	).Decode(&user)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found")
		return
	}

	isInWishlist := false
	for _, id := range user.Wishlist {
		if id == productID {
			isInWishlist = true
			break
		}
	}

	var update bson.M
	var message string

	if isInWishlist {
		// Remove from wishlist
		update = bson.M{
			"$pull": bson.M{"wishlist": productID},
			"$set":  bson.M{"updated_at": time.Now()},
		}
		message = "Product removed from wishlist"
	} else {
		// Add to wishlist
		update = bson.M{
			"$addToSet": bson.M{"wishlist": productID},
			"$set":      bson.M{"updated_at": time.Now()},
		}
		message = "Product added to wishlist"
	}

	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": userID},
		update,
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update wishlist")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, message, gin.H{
		"in_wishlist": !isInWishlist,
	})
}
