package database

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreateIndexes(db *mongo.Database) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Product indexes
	productCollection := db.Collection("products")

	// Text search index
	productTextIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "name", Value: "text"},
			{Key: "description", Value: "text"},
			{Key: "brand", Value: "text"},
			{Key: "tags", Value: "text"},
		},
		Options: options.Index().
			SetWeights(bson.D{
				{Key: "name", Value: 10},
				{Key: "brand", Value: 5},
				{Key: "tags", Value: 3},
				{Key: "description", Value: 1},
			}).
			SetName("product_search_index"),
	}

	// Additional useful indexes
	productIndexes := []mongo.IndexModel{
		productTextIndex,
		{
			Keys:    bson.D{{Key: "category_id", Value: 1}},
			Options: options.Index().SetName("category_idx"),
		},
		{
			Keys:    bson.D{{Key: "is_active", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().SetName("active_products_idx"),
		},
		{
			Keys:    bson.D{{Key: "price", Value: 1}},
			Options: options.Index().SetName("price_idx"),
		},
		{
			Keys:    bson.D{{Key: "rating", Value: -1}},
			Options: options.Index().SetName("rating_idx"),
		},
	}

	_, err := productCollection.Indexes().CreateMany(ctx, productIndexes)
	if err != nil {
		log.Printf("Error creating product indexes: %v", err)
		return err
	}

	// Category indexes
	categoryCollection := db.Collection("categories")
	categoryTextIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "name", Value: "text"},
			{Key: "description", Value: "text"},
		},
		Options: options.Index().SetName("category_search_index"),
	}

	_, err = categoryCollection.Indexes().CreateOne(ctx, categoryTextIndex)
	if err != nil {
		log.Printf("Error creating category indexes: %v", err)
		return err
	}

	log.Println("✅ All search indexes created successfully")
	return nil
}
