# frappuccino

![erd.png](erd.png)

# ☕ Coffee Shop Management API

A RESTful API for managing a coffee shop's menu, inventory, orders, and reports. Built with Go, PostgreSQL, and Docker.

## 🔧 All Errors Fixed

This project had **20+ errors** across 9 files. All issues have been identified and corrected. See [ERROR_FIXES.md](ERROR_FIXES.md) for detailed information about each fix.

### Key Fixes:
- ✅ Fixed syntax errors in `database.go` (typos, wrong method names)
- ✅ Removed duplicate `Inventory` struct in `models.go`
- ✅ Created missing `utils.go` with helper functions
- ✅ Fixed field name `UpdateAt` → `UpdatedAt` in repositories
- ✅ Rewrote `inventory_repository_postgres.go` (was duplicate of menu repository)
- ✅ Fixed method names in handlers and main.go
- ✅ Added missing interface methods in services

## 📋 Features

### Core Functionality
- **Menu Management**: Create, read, update, and delete menu items
- **Inventory Tracking**: Manage ingredients with automatic deduction on order closure
- **Order Processing**: Create orders, track status, and close orders with inventory validation
- **Advanced Reporting**: 
  - Full-text search across menu and orders
  - Sales analytics and popular items
  - Time-based order statistics
  - Batch order processing

### Technical Features
- **Database Triggers**: Automatic inventory management when orders are closed
- **Transaction Support**: All multi-step operations use database transactions
- **JSONB Support**: Store custom order preferences
- **Full-Text Search**: PostgreSQL full-text search for menu items and customers
- **Pagination**: Efficient data retrieval with configurable page sizes

## 🚀 Quick Start

### Prerequisites
- Docker and Docker Compose
- (Optional) Go 1.23+ for local development

### Running with Docker (Recommended)

```bash
# Clone or navigate to project directory
cd cofe-project

# Start the application
docker-compose up --build

# The API will be available at http://localhost:8080
```

### Running Locally

```bash
# Install dependencies
go mod download

# Set environment variables
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=latte
export DB_PASSWORD=latte
export DB_NAME=frappuccino

# Run the application
go run main.go
```

## 📚 API Documentation

### Menu Endpoints

```bash
# Get all menu items
GET /menu

# Get specific menu item
GET /menu/{id}

# Create menu item
POST /menu
{
    "name": "Cappuccino",
    "description": "Espresso with steamed milk foam",
    "price": 5.00,
    "category": "Coffee",
    "tags": ["hot", "milk", "classic"],
    "is_available": true
}

# Update menu item
PUT /menu/{id}
{
    "name": "Cappuccino",
    "price": 5.50,
    ...
}

# Delete menu item
DELETE /menu/{id}
```

### Inventory Endpoints

```bash
# Get all inventory
GET /inventory

# Get specific inventory item
GET /inventory/{id}

# Get paginated leftovers
GET /inventory/getLeftOvers?sortBy=quantity&page=1&pageSize=10
# sortBy: "quantity" or "name"

# Create inventory item
POST /inventory
{
    "name": "Espresso Beans",
    "quantity": 5000,
    "unit": "g"
}

# Update inventory
PUT /inventory/{id}
{
    "quantity": 6000
}

# Delete inventory item
DELETE /inventory/{id}
```

### Order Endpoints

```bash
# Get all orders
GET /orders

# Get specific order
GET /orders/{id}

# Create order
POST /orders
{
    "customer_name": "John Doe",
    "items": [
        {
            "menu_item_id": 1,
            "quantity": 2,
            "price_at_order": 3.00,
            "customization": {"sugar": "none", "milk": "oat"}
        }
    ]
}

# Update order
PUT /orders/{id}

# Close order (triggers inventory deduction)
POST /orders/{id}/close

# Delete order
DELETE /orders/{id}

# Get ordered items count by date range
GET /orders/numberOfOrderedItems?startDate=2024-01-01&endDate=2024-12-31

# Batch process multiple orders
POST /orders/batch-process
{
    "orders": [
        { "customer_name": "Alice", "items": [...] },
        { "customer_name": "Bob", "items": [...] }
    ]
}
```

### Report Endpoints

```bash
# Full-text search
GET /reports/search?q=coffee&filter=all&minPrice=0&maxPrice=10
# filter: "all", "menu", or "orders"

# Get total sales (closed orders only)
GET /reports/total-sales

# Get popular items (sorted by order count)
GET /reports/popular-items

# Get ordered items by time period
GET /orderedItemsByPeriod?period=month&year=2024
GET /orderedItemsByPeriod?period=day&month=january&year=2024
# period: "day" or "month"
```

## 🗄️ Database Schema

The database includes the following tables:

- **menu_items**: Store menu items with tags and pricing
- **inventory**: Track ingredients with quantities and units
- **orders**: Store customer orders with status tracking
- **order_items**: Individual items within each order
- **menu_item_ingredients**: Link menu items to required ingredients
- **order_status_history**: Track order status changes
- **price_history**: Track menu item price changes
- **inventory_transactions**: Log all inventory changes

### Database Triggers

1. **order status tracking**: Automatically logs status changes to history
2. **inventory management**: When order is closed:
   - Validates sufficient inventory
   - Deducts ingredients automatically
   - Creates inventory transaction records
   - Prevents closure if ingredients insufficient

## 🧪 Testing

Run the included test script to verify all endpoints:

```bash
# Make sure the API is running
docker-compose up

# In another terminal, run tests
chmod +x test_api.sh
./test_api.sh
```

### Manual Testing Examples

```bash
# Create a menu item
curl -X POST http://localhost:8080/menu \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Vanilla Latte",
    "description": "Latte with vanilla syrup",
    "price": 5.50,
    "category": "Coffee",
    "tags": ["hot", "sweet"],
    "is_available": true
  }'

# Create an order
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "customer_name": "Jane Smith",
    "items": [
      {
        "menu_item_id": 1,
        "quantity": 1,
        "price_at_order": 3.00
      }
    ]
  }'

# Close the order (will deduct inventory)
curl -X POST http://localhost:8080/orders/36/close

# Search for items
curl "http://localhost:8080/reports/search?q=latte&filter=menu"

# Get sales report
curl http://localhost:8080/reports/total-sales
```

## 📁 Project Structure

```
cofe-project/
├── main.go                     # Application entry point
├── go.mod                      # Go module dependencies
├── Dockerfile                  # Docker image definition
├── docker-compose.yml          # Multi-container setup
├── init.sql                    # Database initialization
├── test_api.sh                 # API testing script
├── ERROR_FIXES.md              # Detailed error documentation
├── README.md                   # This file
├── config/
│   └── database.go            # Database connection
├── internal/
│   └── models/
│       └── models.go          # Data models and structs
└── storage/
    ├── handler/               # HTTP handlers
    │   ├── utils.go
    │   ├── inventory_handler.go
    │   ├── menu_handler.go
    │   ├── order_handler.go
    │   └── report_handler.go
    ├── repository/            # Database layer
    │   ├── inventory_repository_postgres.go
    │   ├── menu_repository.go
    │   ├── order_repository.go
    │   └── report_repository.go
    └── service/              # Business logic
        ├── inventory_service.go
        ├── menu_service.go
        ├── order_service.go
        └── report_service.go
```

## 🛠️ Architecture

The application follows a clean architecture pattern:

1. **Handler Layer**: HTTP request handling and validation
2. **Service Layer**: Business logic and orchestration
3. **Repository Layer**: Database operations and queries
4. **Model Layer**: Data structures and types

### Key Design Decisions

- **Transaction Management**: Critical operations (create order, close order) use transactions
- **Status Validation**: Orders cannot be updated or deleted after closure
- **Inventory Safety**: Database triggers ensure inventory consistency
- **Error Handling**: Descriptive error messages at each layer
- **JSON Support**: Custom order preferences stored as JSONB

## 🐛 Common Issues

### Issue: "insufficient ingredients"
**Cause**: Trying to close an order when inventory is too low
**Solution**: Check inventory levels before closing orders

### Issue: Port 8080 already in use
**Solution**: Change port in docker-compose.yml or stop conflicting service

### Issue: Database connection failed
**Solution**: Ensure PostgreSQL container is running: `docker-compose ps`

## 📝 Development Notes

### Adding New Endpoints

1. Define model in `internal/models/models.go`
2. Create repository interface and implementation
3. Implement service layer with business logic
4. Create handler with HTTP routing
5. Register route in `main.go`

### Database Migrations

Modify `init.sql` for schema changes. To apply:
```bash
docker-compose down -v  # Remove volumes
docker-compose up --build  # Rebuild with new schema
```

## 🤝 Contributing

1. Check [ERROR_FIXES.md](ERROR_FIXES.md) for known issues
2. Follow existing code structure and patterns
3. Add tests for new functionality
4. Update documentation

## 📄 License

This project is provided as-is for educational and commercial use.

## 🙋 Support

For issues or questions:
1. Check ERROR_FIXES.md for common problems
2. Review API documentation above
3. Test with the provided test script

---

**Built with ❤️ and fixed with 🔧**