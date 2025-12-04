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

type WishlistHandler struct {
	db *mongo.Database
}

func NewWishlistHandler(db *mongo.Database) *WishlistHandler {
	return &WishlistHandler{db: db}
}

func (h *WishlistHandler) GetWishlist(c *gin.Context) {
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

	collection := h.db.Collection("wishlists")
	var wishlist models.Wishlist

	err := collection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&wishlist)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			// Create empty wishlist if it doesn't exist
			wishlist = models.Wishlist{
				ID:        uuid.New().String(),
				UserID:    userID,
				Items:     []models.WishlistItem{},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			_, err = collection.InsertOne(context.Background(), wishlist)
			if err != nil {
				utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create wishlist")
				return
			}
		} else {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch wishlist")
			return
		}
	}

	utils.SuccessResponse(c, http.StatusOK, "Wishlist retrieved successfully", wishlist)
}

func (h *WishlistHandler) AddToWishlist(c *gin.Context) {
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

	var req models.AddToWishlistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Get product details
	productCollection := h.db.Collection("products")
	var product models.Product

	err := productCollection.FindOne(
		context.Background(),
		bson.M{"_id": req.ProductID},
	).Decode(&product)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found")
		return
	}

	// Get or create wishlist
	wishlistCollection := h.db.Collection("wishlists")
	var wishlist models.Wishlist

	err = wishlistCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&wishlist)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			// Create new wishlist
			wishlist = models.Wishlist{
				ID:        uuid.New().String(),
				UserID:    userID,
				Items:     []models.WishlistItem{},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
		} else {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch wishlist")
			return
		}
	}

	// Check if item already exists in wishlist
	for _, item := range wishlist.Items {
		if item.ProductID == req.ProductID {
			utils.ErrorResponse(c, http.StatusBadRequest, "Product already in wishlist")
			return
		}
	}

	// Add new item to wishlist
	newItem := models.WishlistItem{
		ProductID:   product.ID,
		ProductName: product.Name,
		Image:       product.Thumbnail,
		Price:       product.Price,
		Brand:       product.Brand,
		IsAvailable: product.IsActive,
		InStock:     product.Stock > 0,
		AddedAt:     time.Now(),
	}

	wishlist.Items = append(wishlist.Items, newItem)
	wishlist.UpdatedAt = time.Now()

	// Save wishlist
	if wishlist.CreatedAt.IsZero() {
		// New wishlist - insert
		_, err = wishlistCollection.InsertOne(context.Background(), wishlist)
	} else {
		// Existing wishlist - update
		_, err = wishlistCollection.UpdateOne(
			context.Background(),
			bson.M{"user_id": userID},
			bson.M{"$set": wishlist},
		)
	}

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update wishlist")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product added to wishlist successfully", wishlist)
}

func (h *WishlistHandler) RemoveFromWishlist(c *gin.Context) {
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

	// Get wishlist
	wishlistCollection := h.db.Collection("wishlists")
	var wishlist models.Wishlist

	err := wishlistCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&wishlist)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Wishlist not found")
		return
	}

	// Find and remove item
	itemFound := false
	newItems := []models.WishlistItem{}

	for _, item := range wishlist.Items {
		if item.ProductID == productID {
			itemFound = true
			continue // Skip this item (remove it)
		}
		newItems = append(newItems, item)
	}

	if !itemFound {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found in wishlist")
		return
	}

	wishlist.Items = newItems
	wishlist.UpdatedAt = time.Now()

	// Update wishlist
	_, err = wishlistCollection.UpdateOne(
		context.Background(),
		bson.M{"user_id": userID},
		bson.M{"$set": wishlist},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update wishlist")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product removed from wishlist successfully", wishlist)
}

func (h *WishlistHandler) ToggleWishlist(c *gin.Context) {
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

	// Get product details
	productCollection := h.db.Collection("products")
	var product models.Product

	err := productCollection.FindOne(
		context.Background(),
		bson.M{"_id": productID},
	).Decode(&product)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found")
		return
	}

	// Get or create wishlist
	wishlistCollection := h.db.Collection("wishlists")
	var wishlist models.Wishlist

	err = wishlistCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&wishlist)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			// Create new wishlist
			wishlist = models.Wishlist{
				ID:        uuid.New().String(),
				UserID:    userID,
				Items:     []models.WishlistItem{},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
		} else {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch wishlist")
			return
		}
	}

	// Check if item exists
	itemExists := false
	newItems := []models.WishlistItem{}

	for _, item := range wishlist.Items {
		if item.ProductID == productID {
			itemExists = true
			continue // Remove it
		}
		newItems = append(newItems, item)
	}

	message := ""
	inWishlist := false

	if itemExists {
		// Item was removed
		wishlist.Items = newItems
		message = "Product removed from wishlist"
		inWishlist = false
	} else {
		// Add item
		newItem := models.WishlistItem{
			ProductID:   product.ID,
			ProductName: product.Name,
			Image:       product.Thumbnail,
			Price:       product.Price,
			Brand:       product.Brand,
			IsAvailable: product.IsActive,
			InStock:     product.Stock > 0,
			AddedAt:     time.Now(),
		}
		wishlist.Items = append(wishlist.Items, newItem)
		message = "Product added to wishlist"
		inWishlist = true
	}

	wishlist.UpdatedAt = time.Now()

	// Save wishlist
	if wishlist.CreatedAt.IsZero() {
		_, err = wishlistCollection.InsertOne(context.Background(), wishlist)
	} else {
		_, err = wishlistCollection.UpdateOne(
			context.Background(),
			bson.M{"user_id": userID},
			bson.M{"$set": wishlist},
		)
	}

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update wishlist")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, message, gin.H{
		"in_wishlist": inWishlist,
		"total_items": len(wishlist.Items),
	})
}

func (h *WishlistHandler) CheckWishlistStatus(c *gin.Context) {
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

	// Get wishlist
	wishlistCollection := h.db.Collection("wishlists")
	var wishlist models.Wishlist

	err := wishlistCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&wishlist)

	inWishlist := false

	if err == nil {
		// Check if product exists
		for _, item := range wishlist.Items {
			if item.ProductID == productID {
				inWishlist = true
				break
			}
		}
	}

	utils.SuccessResponse(c, http.StatusOK, "Wishlist status checked", gin.H{
		"in_wishlist": inWishlist,
		"product_id":  productID,
	})
}

func (h *WishlistHandler) ClearWishlist(c *gin.Context) {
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

	// Get wishlist
	wishlistCollection := h.db.Collection("wishlists")
	var wishlist models.Wishlist

	err := wishlistCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&wishlist)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Wishlist not found")
		return
	}

	// Clear all items
	wishlist.Items = []models.WishlistItem{}
	wishlist.UpdatedAt = time.Now()

	// Update wishlist
	_, err = wishlistCollection.UpdateOne(
		context.Background(),
		bson.M{"user_id": userID},
		bson.M{"$set": wishlist},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to clear wishlist")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Wishlist cleared successfully", wishlist)
}

func (h *WishlistHandler) MoveToCart(c *gin.Context) {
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

	// Check if product exists in wishlist
	wishlistCollection := h.db.Collection("wishlists")
	var wishlist models.Wishlist

	err := wishlistCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&wishlist)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Wishlist not found")
		return
	}

	// Find product in wishlist
	productFound := false
	newItems := []models.WishlistItem{}

	for _, item := range wishlist.Items {
		if item.ProductID == productID {
			productFound = true

			// Check if product is available and in stock
			if !item.IsAvailable {
				utils.ErrorResponse(c, http.StatusBadRequest, "Product is not available")
				return
			}
			if !item.InStock {
				utils.ErrorResponse(c, http.StatusBadRequest, "Product is out of stock")
				return
			}

			continue // Remove from wishlist
		}
		newItems = append(newItems, item)
	}

	if !productFound {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found in wishlist")
		return
	}

	// Add to cart
	cartCollection := h.db.Collection("carts")
	var cart models.Cart

	err = cartCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&cart)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			cart = models.Cart{
				ID:        uuid.New().String(),
				UserID:    userID,
				Items:     []models.CartItem{},
				Subtotal:  0,
				Total:     0,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
		} else {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch cart")
			return
		}
	}

	// Get product details
	productCollection := h.db.Collection("products")
	var product models.Product

	err = productCollection.FindOne(
		context.Background(),
		bson.M{"_id": productID},
	).Decode(&product)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found")
		return
	}

	// Add to cart
	cartItem := models.CartItem{
		ProductID:   product.ID,
		ProductName: product.Name,
		Image:       product.Thumbnail,
		Price:       product.Price,
		Quantity:    1,
		Subtotal:    product.Price,
	}

	cart.Items = append(cart.Items, cartItem)
	cart.Subtotal += cartItem.Subtotal
	cart.Total = cart.Subtotal
	cart.UpdatedAt = time.Now()

	// Save cart
	if cart.CreatedAt.IsZero() {
		_, err = cartCollection.InsertOne(context.Background(), cart)
	} else {
		_, err = cartCollection.UpdateOne(
			context.Background(),
			bson.M{"user_id": userID},
			bson.M{"$set": cart},
		)
	}

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to add to cart")
		return
	}

	// Remove from wishlist
	wishlist.Items = newItems
	wishlist.UpdatedAt = time.Now()

	_, err = wishlistCollection.UpdateOne(
		context.Background(),
		bson.M{"user_id": userID},
		bson.M{"$set": wishlist},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update wishlist")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product moved to cart successfully", gin.H{
		"cart":     cart,
		"wishlist": wishlist,
	})
}
