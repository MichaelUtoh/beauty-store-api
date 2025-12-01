.PHONY: help run build test clean swagger docker-up docker-down migrate

help:
	@echo "Available commands:"
	@echo "  make run         - Run the application"
	@echo "  make build       - Build the application"
	@echo "  make test        - Run tests"
	@echo "  make swagger     - Generate Swagger documentation"
	@echo "  make clean       - Clean build files"
	@echo "  make docker-up   - Start MongoDB with Docker"
	@echo "  make docker-down - Stop MongoDB Docker container"

run:
	@echo "Starting application..."
	go run cmd/api/main.go

build:
	@echo "Building application..."
	go build -o bin/api cmd/api/main.go

test:
	@echo "Running tests..."
	go test -v ./...

swagger:
	@echo "Generating Swagger documentation..."
	swag init -g cmd/api/main.go -o docs

clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -rf docs/

docker-up:
	@echo "Starting MongoDB..."
	docker run -d --name beauty-mongo -p 27017:27017 mongo:latest

docker-down:
	@echo "Stopping MongoDB..."
	docker stop beauty-mongo
	docker rm beauty-mongo

dev:
	@echo "Starting development mode with hot reload..."
	@echo "Install air: go install github.com/cosmtrek/air@latest"
	air

## 🔐 Security Best Practices

1. **Never commit .env file** - Use .env.example instead
2. **Use strong JWT secrets** - Generate with `openssl rand -base64 64`
3. **Hash passwords** - Use bcrypt with cost factor 12+
4. **Validate all inputs** - Use validator package
5. **Rate limiting** - Implement for auth endpoints
6. **HTTPS in production** - Always use TLS
7. **Input sanitization** - Prevent injection attacks
8. **CORS configuration** - Whitelist allowed origins

## 📦 Database Indexes (MongoDB)

Create these indexes for optimal performance:

```javascript
// Users collection
db.users.createIndex({ "email": 1 }, { unique: true })
db.users.createIndex({ "created_at": -1 })

// Products collection
db.products.createIndex({ "name": "text", "description": "text" })
db.products.createIndex({ "category_id": 1 })
db.products.createIndex({ "is_active": 1, "created_at": -1 })
db.products.createIndex({ "price": 1 })

// Orders collection
db.orders.createIndex({ "user_id": 1, "created_at": -1 })
db.orders.createIndex({ "status": 1 })

// Reviews collection
db.reviews.createIndex({ "product_id": 1, "created_at": -1 })
db.reviews.createIndex({ "user_id": 1 })

// Cart collection
db.carts.createIndex({ "user_id": 1 }, { unique: true })
```

## 🧪 Testing Strategy

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 🚀 Deployment Checklist

- [ ] Set strong JWT_SECRET
- [ ] Configure production MongoDB URI
- [ ] Set GIN_MODE=release
- [ ] Configure CORS for production domain
- [ ] Set up SSL/TLS certificates
- [ ] Configure environment variables
- [ ] Set up monitoring and logging
- [ ] Configure backup strategy
- [ ] Set up CI/CD pipeline
- [ ] Test all endpoints
- [ ] Load testing
- [ ] Security audit

## 📚 API Documentation

After running `make swagger`, access documentation at:
- http://localhost:8080/swagger/index.html

## 🔄 Development Workflow

```bash
# 1. Start MongoDB
make docker-up

# 2. Generate Swagger docs
make swagger

# 3. Run the application
make run

# 4. Test the API
curl http://localhost:8080/api/v1/health