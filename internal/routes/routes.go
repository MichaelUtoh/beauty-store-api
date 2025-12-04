package routes

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/michaelutoh/beauty-store-api/internal/config"
	"github.com/michaelutoh/beauty-store-api/internal/handlers"
	"github.com/michaelutoh/beauty-store-api/internal/middleware"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupRoutes(db *mongo.Client, cfg *config.Config) *gin.Engine {
	router := gin.Default()
	router.Use(cors.Default())

	// Middleware
	router.Use(middleware.Logger())
	router.Use(middleware.CORSMiddleware(cfg))
	router.Use(gin.Recovery())

	// Get database instance
	database := db.Database(cfg.MongoDatabase)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(database, cfg)
	cartHandler := handlers.NewCartHandler(database)
	categoryHandler := handlers.NewCategoryHandler(database)
	productHandler := handlers.NewProductHandler(database)
	searchHandler := handlers.NewSearchHandler(database)
	userHandler := handlers.NewUserHandler(database)
	wishlistHandler := handlers.NewWishlistHandler(database)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Beauty Store API is running",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		search := v1.Group("/search")
		{
			search.GET("", searchHandler.SearchProducts)
			search.GET("/all", searchHandler.SearchAll)
			search.GET("/suggestions", searchHandler.GetSearchSuggestions)
		}

		// Products (public)
		products := v1.Group("/products")
		{
			// products.POST("", productHandler.CreateProduct)
			products.GET("", productHandler.GetProducts)
			products.GET("/:id", productHandler.GetProduct)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			// User profile
			protected.GET("/profile", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{
					"user_id": c.GetString("user_id"),
					"email":   c.GetString("email"),
				})
			})

			products := protected.Group("/products")
			{
				products.POST("", productHandler.CreateProduct)
				products.POST("/:id/images", productHandler.UploadProductImages)
				products.PATCH("/:id/image", productHandler.DeleteProductImage)
			}

			categories := protected.Group("/categories")
			{
				categories.POST("", categoryHandler.CreateCategory)
				categories.PUT("/:id", categoryHandler.UpdateCategory)
				categories.DELETE("/:id", categoryHandler.DeleteCategory)
			}

			users := protected.Group("/users")
			{
				users.GET("/me", userHandler.GetCurrentUser)
				users.PUT("/me", userHandler.UpdateCurrentUser)
				users.PUT("/me/password", userHandler.UpdateCurrentUser)

				users.POST("/me/addresses", userHandler.AddAddress)
				users.PUT("/me/addresses/:address_id", userHandler.UpdateAddress)
				users.DELETE("/me/addresses/:address_id", userHandler.DeleteAddress)

				users.POST("/me/avatar", userHandler.UpdateAvatar)
				users.DELETE("/me/avatar", userHandler.DeleteAvatar)
			}

			wishlists := protected.Group("/wishlists")
			{
				wishlists.GET("", wishlistHandler.GetWishlist)
				wishlists.GET("/check/:product_id", wishlistHandler.CheckWishlistStatus)
				wishlists.POST("/items", wishlistHandler.AddToWishlist)
				wishlists.POST("/toggle/:product_id", wishlistHandler.ToggleWishlist)
				wishlists.POST("/move-to-cart/:product_id", wishlistHandler.MoveToCart)
				wishlists.DELETE("/items/:product_id", wishlistHandler.RemoveFromWishlist)
				wishlists.DELETE("/clear", wishlistHandler.ClearWishlist)
			}

			// Cart routes
			cart := protected.Group("/cart")
			{
				cart.GET("", cartHandler.GetCart)
				cart.GET("/count", cartHandler.GetCartItemCount)
				cart.POST("/items", cartHandler.AddToCart)
				cart.PUT("/items/:product_id", cartHandler.UpdateCartItem)
				cart.DELETE("/items/:product_id", cartHandler.RemoveFromCart)
				cart.DELETE("/clear", cartHandler.ClearCart)
			}

			// Orders routes
			orders := protected.Group("/orders")
			{
				orders.GET("", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Get orders"})
				})
				orders.POST("", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Create order"})
				})
				orders.GET("/:id", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Get order"})
				})
			}

			// Wishlist
			protected.POST("/wishlist/:productId", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Add to wishlist"})
			})
			protected.DELETE("/wishlist/:productId", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Remove from wishlist"})
			})
		}

		// Categories
		categories := v1.Group("/categories")
		{
			categories.GET("", categoryHandler.GetCategories)
			categories.GET("/:id", categoryHandler.GetCategory)
			// categories.GET("", func(c *gin.Context) {
			// 	c.JSON(http.StatusOK, gin.H{"message": "Get categories"})
			// })
			// categories.GET("/:id", func(c *gin.Context) {
			// 	c.JSON(http.StatusOK, gin.H{"message": "Get category"})
			// })
		}

		// Reviews
		reviews := v1.Group("/reviews")
		{
			reviews.GET("/product/:productId", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Get product reviews"})
			})
			reviews.POST("", middleware.AuthMiddleware(cfg), func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Create review"})
			})
		}

		// Guides
		guides := v1.Group("/guides")
		{
			guides.GET("", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Get guides"})
			})
			guides.GET("/:id", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Get guide"})
			})
		}

		// Polls
		polls := v1.Group("/polls")
		{
			polls.GET("", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Get polls"})
			})
			polls.POST("/:id/vote", middleware.AuthMiddleware(cfg), func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Vote on poll"})
			})
		}

		// Routines
		routines := v1.Group("/routines")
		{
			routines.GET("", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Get routines"})
			})
			routines.GET("/:id", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Get routine"})
			})
		}
	}

	return router
}
