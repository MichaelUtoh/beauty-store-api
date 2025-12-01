package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/michaelutoh/beauty-store-api/internal/models"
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
	if req.Avatar != "" {
		updateDoc["avatar"] = req.Avatar
	}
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
