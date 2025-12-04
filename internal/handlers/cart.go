// internal/handlers/cart.go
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

type CartHandler struct {
	db *mongo.Database
}

func NewCartHandler(db *mongo.Database) *CartHandler {
	return &CartHandler{db: db}
}

func (h *CartHandler) GetCart(c *gin.Context) {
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

	collection := h.db.Collection("carts")
	var cart models.Cart

	err := collection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&cart)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			// Create empty cart if it doesn't exist
			cart = models.Cart{
				ID:        uuid.New().String(),
				UserID:    userID,
				Items:     []models.CartItem{},
				Subtotal:  0,
				Total:     0,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			_, err = collection.InsertOne(context.Background(), cart)
			if err != nil {
				utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create cart")
				return
			}
		} else {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch cart")
			return
		}
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart retrieved successfully", cart)
}

func (h *CartHandler) AddToCart(c *gin.Context) {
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

	var req models.AddToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Validate quantity
	if req.Quantity < 1 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Quantity must be at least 1")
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

	// Check if product is active
	if !product.IsActive {
		utils.ErrorResponse(c, http.StatusBadRequest, "Product is not available")
		return
	}

	// Check stock
	if product.Stock < req.Quantity {
		utils.ErrorResponse(c, http.StatusBadRequest, "Insufficient stock")
		return
	}

	// Get or create cart
	cartCollection := h.db.Collection("carts")
	var cart models.Cart

	err = cartCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&cart)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			// Create new cart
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

	// Check if item already exists in cart
	itemExists := false
	for i, item := range cart.Items {
		if item.ProductID == req.ProductID &&
			((req.VariantID == nil && item.VariantID == nil) ||
				(req.VariantID != nil && item.VariantID != nil && *item.VariantID == *req.VariantID)) {
			// Update quantity
			cart.Items[i].Quantity += req.Quantity
			cart.Items[i].Subtotal = cart.Items[i].Price * float64(cart.Items[i].Quantity)
			itemExists = true
			break
		}
	}

	// Add new item if it doesn't exist
	if !itemExists {
		price := product.Price
		variantName := ""

		// If variant is selected, get variant price
		if req.VariantID != nil {
			for _, variant := range product.Variants {
				if variant.ID == *req.VariantID {
					price = variant.Price
					variantName = variant.Name
					break
				}
			}
		}

		newItem := models.CartItem{
			ProductID:   req.ProductID,
			ProductName: product.Name,
			Image:       product.Thumbnail,
			VariantID:   req.VariantID,
			VariantName: variantName,
			Price:       price,
			Quantity:    req.Quantity,
			Subtotal:    price * float64(req.Quantity),
		}

		cart.Items = append(cart.Items, newItem)
	}

	// Recalculate totals
	cart.Subtotal = 0
	for _, item := range cart.Items {
		cart.Subtotal += item.Subtotal
	}
	cart.Total = cart.Subtotal
	cart.UpdatedAt = time.Now()

	// Save cart
	if cart.CreatedAt.IsZero() {
		// New cart - insert
		_, err = cartCollection.InsertOne(context.Background(), cart)
	} else {
		// Existing cart - update
		_, err = cartCollection.UpdateOne(
			context.Background(),
			bson.M{"user_id": userID},
			bson.M{"$set": cart},
		)
	}

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update cart")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Item added to cart successfully", cart)
}

func (h *CartHandler) UpdateCartItem(c *gin.Context) {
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

	var req models.UpdateCartItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Validate quantity
	if req.Quantity < 1 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Quantity must be at least 1")
		return
	}

	// Get cart
	cartCollection := h.db.Collection("carts")
	var cart models.Cart

	err := cartCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&cart)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Cart not found")
		return
	}

	// Find and update item
	itemFound := false
	for i, item := range cart.Items {
		matchesProduct := item.ProductID == productID
		matchesVariant := (req.VariantID == nil && item.VariantID == nil) ||
			(req.VariantID != nil && item.VariantID != nil && *item.VariantID == *req.VariantID)

		if matchesProduct && matchesVariant {
			// Check stock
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

			if product.Stock < req.Quantity {
				utils.ErrorResponse(c, http.StatusBadRequest, "Insufficient stock")
				return
			}

			cart.Items[i].Quantity = req.Quantity
			cart.Items[i].Subtotal = cart.Items[i].Price * float64(req.Quantity)
			itemFound = true
			break
		}
	}

	if !itemFound {
		utils.ErrorResponse(c, http.StatusNotFound, "Item not found in cart")
		return
	}

	// Recalculate totals
	cart.Subtotal = 0
	for _, item := range cart.Items {
		cart.Subtotal += item.Subtotal
	}
	cart.Total = cart.Subtotal
	cart.UpdatedAt = time.Now()

	// Update cart
	_, err = cartCollection.UpdateOne(
		context.Background(),
		bson.M{"user_id": userID},
		bson.M{"$set": cart},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update cart")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart item updated successfully", cart)
}

func (h *CartHandler) RemoveFromCart(c *gin.Context) {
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
	variantID := c.Query("variant_id")

	// Get cart
	cartCollection := h.db.Collection("carts")
	var cart models.Cart

	err := cartCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&cart)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Cart not found")
		return
	}

	// Find and remove item
	itemFound := false
	newItems := []models.CartItem{}

	for _, item := range cart.Items {
		matchesProduct := item.ProductID == productID
		matchesVariant := (variantID == "" && item.VariantID == nil) ||
			(variantID != "" && item.VariantID != nil && *item.VariantID == variantID)

		if matchesProduct && matchesVariant {
			itemFound = true
			continue // Skip this item (remove it)
		}
		newItems = append(newItems, item)
	}

	if !itemFound {
		utils.ErrorResponse(c, http.StatusNotFound, "Item not found in cart")
		return
	}

	cart.Items = newItems

	// Recalculate totals
	cart.Subtotal = 0
	for _, item := range cart.Items {
		cart.Subtotal += item.Subtotal
	}
	cart.Total = cart.Subtotal
	cart.UpdatedAt = time.Now()

	// Update cart
	_, err = cartCollection.UpdateOne(
		context.Background(),
		bson.M{"user_id": userID},
		bson.M{"$set": cart},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update cart")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Item removed from cart successfully", cart)
}

func (h *CartHandler) ClearCart(c *gin.Context) {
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

	// Get cart
	cartCollection := h.db.Collection("carts")
	var cart models.Cart

	err := cartCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&cart)

	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Cart not found")
		return
	}

	// Clear all items
	cart.Items = []models.CartItem{}
	cart.Subtotal = 0
	cart.Total = 0
	cart.UpdatedAt = time.Now()

	// Update cart
	_, err = cartCollection.UpdateOne(
		context.Background(),
		bson.M{"user_id": userID},
		bson.M{"$set": cart},
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to clear cart")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart cleared successfully", cart)
}

func (h *CartHandler) GetCartItemCount(c *gin.Context) {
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

	// Get cart
	cartCollection := h.db.Collection("carts")
	var cart models.Cart

	err := cartCollection.FindOne(
		context.Background(),
		bson.M{"user_id": userID},
	).Decode(&cart)

	if err != nil {
		// Return 0 if cart doesn't exist
		utils.SuccessResponse(c, http.StatusOK, "Cart count retrieved", gin.H{
			"count": 0,
			"total": 0,
		})
		return
	}

	// Count total items
	totalItems := 0
	for _, item := range cart.Items {
		totalItems += item.Quantity
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart count retrieved", gin.H{
		"count": totalItems,
		"total": cart.Total,
	})
}
