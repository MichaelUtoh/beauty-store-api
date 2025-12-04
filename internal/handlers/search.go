package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/michaelutoh/beauty-store-api/internal/models"
	"github.com/michaelutoh/beauty-store-api/internal/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type SearchHandler struct {
	db *mongo.Database
}

func NewSearchHandler(db *mongo.Database) *SearchHandler {
	return &SearchHandler{db: db}
}

func (h *SearchHandler) SearchProducts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Search query is required")
		return
	}

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	skip := (page - 1) * limit

	// Build filter
	filter := bson.M{
		"$text":     bson.M{"$search": query},
		"is_active": true,
	}

	// Category filter
	if categoryID := c.Query("category"); categoryID != "" {
		filter["category_id"] = categoryID
	}

	// Price range filter
	if minPrice := c.Query("min_price"); minPrice != "" {
		if price, err := strconv.ParseFloat(minPrice, 64); err == nil {
			if filter["price"] == nil {
				filter["price"] = bson.M{}
			}
			filter["price"].(bson.M)["$gte"] = price
		}
	}
	if maxPrice := c.Query("max_price"); maxPrice != "" {
		if price, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			if filter["price"] == nil {
				filter["price"] = bson.M{}
			}
			filter["price"].(bson.M)["$lte"] = price
		}
	}

	// Brand filter
	if brand := c.Query("brand"); brand != "" {
		filter["brand"] = bson.M{"$regex": brand, "$options": "i"}
	}

	// Skin type filter
	if skinType := c.Query("skin_type"); skinType != "" {
		filter["skin_types"] = skinType
	}

	// In stock filter
	if inStock := c.Query("in_stock"); inStock == "true" {
		filter["stock"] = bson.M{"$gt": 0}
	}

	// Sort options
	sortBy := c.DefaultQuery("sort", "relevance")
	var sortOption bson.D

	switch sortBy {
	case "price_asc":
		sortOption = bson.D{{Key: "price", Value: 1}}
	case "price_desc":
		sortOption = bson.D{{Key: "price", Value: -1}}
	case "rating":
		sortOption = bson.D{{Key: "rating", Value: -1}}
	case "newest":
		sortOption = bson.D{{Key: "created_at", Value: -1}}
	case "relevance":
		sortOption = bson.D{{Key: "score", Value: bson.M{"$meta": "textScore"}}}
	default:
		sortOption = bson.D{{Key: "score", Value: bson.M{"$meta": "textScore"}}}
	}

	// Find options
	findOptions := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(sortOption)

	// Add text score projection for relevance sorting
	if sortBy == "relevance" {
		findOptions.SetProjection(bson.D{
			{Key: "score", Value: bson.M{"$meta": "textScore"}},
		})
	}

	collection := h.db.Collection("products")

	// Execute search
	cursor, err := collection.Find(context.Background(), filter, findOptions)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Search failed")
		return
	}
	defer cursor.Close(context.Background())

	var products []models.Product
	if err = cursor.All(context.Background(), &products); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to decode results")
		return
	}

	// Get total count
	total, _ := collection.CountDocuments(context.Background(), filter)

	// Get search suggestions (alternative spellings, related terms)
	suggestions := h.getSearchSuggestions(query)

	utils.SuccessResponse(c, http.StatusOK, "Search completed", gin.H{
		"query":       query,
		"products":    products,
		"page":        page,
		"limit":       limit,
		"total":       total,
		"total_pages": (total + int64(limit) - 1) / int64(limit),
		"suggestions": suggestions,
	})
}

func (h *SearchHandler) SearchAll(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Search query is required")
		return
	}

	// Search products
	productCollection := h.db.Collection("products")
	productCursor, _ := productCollection.Find(
		context.Background(),
		bson.M{
			"$text":     bson.M{"$search": query},
			"is_active": true,
		},
		options.Find().SetLimit(5),
	)
	var products []models.Product
	productCursor.All(context.Background(), &products)

	// Search categories
	categoryCollection := h.db.Collection("categories")
	categoryCursor, _ := categoryCollection.Find(
		context.Background(),
		bson.M{
			"$text":     bson.M{"$search": query},
			"is_active": true,
		},
		options.Find().SetLimit(5),
	)
	var categories []models.Category
	categoryCursor.All(context.Background(), &categories)

	// Get unique brands
	brands := h.searchBrands(query)

	utils.SuccessResponse(c, http.StatusOK, "Search completed", gin.H{
		"query":      query,
		"products":   products,
		"categories": categories,
		"brands":     brands,
	})
}

func (h *SearchHandler) GetSearchSuggestions(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		utils.SuccessResponse(c, http.StatusOK, "Suggestions retrieved", []string{})
		return
	}

	suggestions := h.getSearchSuggestions(query)

	utils.SuccessResponse(c, http.StatusOK, "Suggestions retrieved", suggestions)
}

func (h *SearchHandler) getSearchSuggestions(query string) []string {
	collection := h.db.Collection("products")

	// Get matching product names
	cursor, err := collection.Find(
		context.Background(),
		bson.M{
			"$or": []bson.M{
				{"name": bson.M{"$regex": query, "$options": "i"}},
				{"brand": bson.M{"$regex": query, "$options": "i"}},
				{"tags": bson.M{"$regex": query, "$options": "i"}},
			},
			"is_active": true,
		},
		options.Find().SetLimit(10).SetProjection(bson.M{
			"name":  1,
			"brand": 1,
		}),
	)

	if err != nil {
		return []string{}
	}
	defer cursor.Close(context.Background())

	suggestions := make(map[string]bool) // Use map to avoid duplicates
	var products []models.Product

	cursor.All(context.Background(), &products)

	for _, product := range products {
		suggestions[product.Name] = true
		if product.Brand != "" {
			suggestions[product.Brand] = true
		}
	}

	// Convert map to slice
	result := []string{}
	for suggestion := range suggestions {
		result = append(result, suggestion)
		if len(result) >= 10 {
			break
		}
	}

	return result
}

func (h *SearchHandler) searchBrands(query string) []string {
	collection := h.db.Collection("products")

	cursor, err := collection.Distinct(
		context.Background(),
		"brand",
		bson.M{
			"brand":     bson.M{"$regex": query, "$options": "i"},
			"is_active": true,
		},
	)

	if err != nil {
		return []string{}
	}

	brands := []string{}
	for _, brand := range cursor {
		if brandStr, ok := brand.(string); ok && brandStr != "" {
			brands = append(brands, brandStr)
			if len(brands) >= 5 {
				break
			}
		}
	}

	return brands
}
