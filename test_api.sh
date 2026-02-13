#!/bin/bash

# Coffee Shop API Test Script
# This script tests all API endpoints to verify the fixes

BASE_URL="http://localhost:8080"
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "🧪 Testing Coffee Shop API"
echo "=========================="
echo ""

# Function to test endpoint
test_endpoint() {
    local method=$1
    local endpoint=$2
    local data=$3
    local description=$4
    
    echo "Testing: $description"
    echo "  $method $endpoint"
    
    if [ -z "$data" ]; then
        response=$(curl -s -X $method "$BASE_URL$endpoint" -w "\n%{http_code}")
    else
        response=$(curl -s -X $method "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -d "$data" \
            -w "\n%{http_code}")
    fi
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -ge 200 ] && [ "$http_code" -lt 300 ]; then
        echo -e "  ${GREEN}✓ Success ($http_code)${NC}"
    else
        echo -e "  ${RED}✗ Failed ($http_code)${NC}"
        echo "  Response: $body"
    fi
    echo ""
}

echo "📋 Menu Endpoints"
echo "-----------------"
test_endpoint "GET" "/menu" "" "Get all menu items"
test_endpoint "GET" "/menu/1" "" "Get menu item by ID"
test_endpoint "POST" "/menu" '{
    "name": "Test Latte",
    "description": "A test latte",
    "price": 5.99,
    "category": "Coffee",
    "tags": ["hot", "test"],
    "is_available": true
}' "Create new menu item"

echo "📦 Inventory Endpoints"
echo "----------------------"
test_endpoint "GET" "/inventory" "" "Get all inventory"
test_endpoint "GET" "/inventory/1" "" "Get inventory item by ID"
test_endpoint "GET" "/inventory/getLeftOvers?sortBy=quantity&page=1&pageSize=5" "" "Get paginated leftovers"
test_endpoint "POST" "/inventory" '{
    "name": "Test Ingredient",
    "quantity": 100,
    "unit": "g"
}' "Create inventory item"

echo "🛒 Order Endpoints"
echo "------------------"
test_endpoint "GET" "/orders" "" "Get all orders"
test_endpoint "GET" "/orders/1" "" "Get order by ID"
test_endpoint "POST" "/orders" '{
    "customer_name": "Test Customer",
    "items": [
        {
            "menu_item_id": 1,
            "quantity": 2,
            "price_at_order": 3.00
        }
    ]
}' "Create new order"

echo "📊 Report Endpoints"
echo "-------------------"
test_endpoint "GET" "/reports/total-sales" "" "Get total sales"
test_endpoint "GET" "/reports/popular-items" "" "Get popular items"
test_endpoint "GET" "/reports/search?q=coffee" "" "Full-text search"
test_endpoint "GET" "/orders/numberOfOrderedItems?startDate=2024-01-01&endDate=2024-12-31" "" "Get ordered items count"
test_endpoint "GET" "/orderedItemsByPeriod?period=month&year=2024" "" "Get items by period"

echo "🎯 Batch Processing"
echo "-------------------"
test_endpoint "POST" "/orders/batch-process" '{
    "orders": [
        {
            "customer_name": "Batch Customer 1",
            "items": [
                {
                    "menu_item_id": 1,
                    "quantity": 1,
                    "price_at_order": 3.00
                }
            ]
        },
        {
            "customer_name": "Batch Customer 2",
            "items": [
                {
                    "menu_item_id": 4,
                    "quantity": 2,
                    "price_at_order": 5.50
                }
            ]
        }
    ]
}' "Batch process orders"

echo "================================"
echo "✅ All tests completed!"
echo ""
echo "To run this script:"
echo "  1. Make sure Docker is running: docker-compose up"
echo "  2. Make script executable: chmod +x test_api.sh"
echo "  3. Run tests: ./test_api.sh"
#!/bin/bash

# Coffee Shop API Test Script
# This script tests all API endpoints to verify the fixes

BASE_URL="http://localhost:8080"
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "🧪 Testing Coffee Shop API"
echo "=========================="
echo ""

# Function to test endpoint
test_endpoint() {
    local method=$1
    local endpoint=$2
    local data=$3
    local description=$4
    
    echo "Testing: $description"
    echo "  $method $endpoint"
    
    if [ -z "$data" ]; then
        response=$(curl -s -X $method "$BASE_URL$endpoint" -w "\n%{http_code}")
    else
        response=$(curl -s -X $method "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -d "$data" \
            -w "\n%{http_code}")
    fi
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -ge 200 ] && [ "$http_code" -lt 300 ]; then
        echo -e "  ${GREEN}✓ Success ($http_code)${NC}"
    else
        echo -e "  ${RED}✗ Failed ($http_code)${NC}"
        echo "  Response: $body"
    fi
    echo ""
}

echo "📋 Menu Endpoints"
echo "-----------------"
test_endpoint "GET" "/menu" "" "Get all menu items"
test_endpoint "GET" "/menu/1" "" "Get menu item by ID"
test_endpoint "POST" "/menu" '{
    "name": "Test Latte",
    "description": "A test latte",
    "price": 5.99,
    "category": "Coffee",
    "tags": ["hot", "test"],
    "is_available": true
}' "Create new menu item"

echo "📦 Inventory Endpoints"
echo "----------------------"
test_endpoint "GET" "/inventory" "" "Get all inventory"
test_endpoint "GET" "/inventory/1" "" "Get inventory item by ID"
test_endpoint "GET" "/inventory/getLeftOvers?sortBy=quantity&page=1&pageSize=5" "" "Get paginated leftovers"
test_endpoint "POST" "/inventory" '{
    "name": "Test Ingredient",
    "quantity": 100,
    "unit": "g"
}' "Create inventory item"

echo "🛒 Order Endpoints"
echo "------------------"
test_endpoint "GET" "/orders" "" "Get all orders"
test_endpoint "GET" "/orders/1" "" "Get order by ID"
test_endpoint "POST" "/orders" '{
    "customer_name": "Test Customer",
    "items": [
        {
            "menu_item_id": 1,
            "quantity": 2,
            "price_at_order": 3.00
        }
    ]
}' "Create new order"

echo "📊 Report Endpoints"
echo "-------------------"
test_endpoint "GET" "/reports/total-sales" "" "Get total sales"
test_endpoint "GET" "/reports/popular-items" "" "Get popular items"
test_endpoint "GET" "/reports/search?q=coffee" "" "Full-text search"
test_endpoint "GET" "/orders/numberOfOrderedItems?startDate=2024-01-01&endDate=2024-12-31" "" "Get ordered items count"
test_endpoint "GET" "/orderedItemsByPeriod?period=month&year=2024" "" "Get items by period"

echo "🎯 Batch Processing"
echo "-------------------"
test_endpoint "POST" "/orders/batch-process" '{
    "orders": [
        {
            "customer_name": "Batch Customer 1",
            "items": [
                {
                    "menu_item_id": 1,
                    "quantity": 1,
                    "price_at_order": 3.00
                }
            ]
        },
        {
            "customer_name": "Batch Customer 2",
            "items": [
                {
                    "menu_item_id": 4,
                    "quantity": 2,
                    "price_at_order": 5.50
                }
            ]
        }
    ]
}' "Batch process orders"

echo "================================"
echo "✅ All tests completed!"
echo ""
echo "To run this script:"
echo "  1. Make sure Docker is running: docker-compose up"
echo "  2. Make script executable: chmod +x test_api.sh"
echo "  3. Run tests: ./test_api.sh"
#!/bin/bash

# Coffee Shop API Test Script
# This script tests all API endpoints to verify the fixes

BASE_URL="http://localhost:8080"
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "🧪 Testing Coffee Shop API"
echo "=========================="
echo ""

# Function to test endpoint
test_endpoint() {
    local method=$1
    local endpoint=$2
    local data=$3
    local description=$4
    
    echo "Testing: $description"
    echo "  $method $endpoint"
    
    if [ -z "$data" ]; then
        response=$(curl -s -X $method "$BASE_URL$endpoint" -w "\n%{http_code}")
    else
        response=$(curl -s -X $method "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -d "$data" \
            -w "\n%{http_code}")
    fi
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -ge 200 ] && [ "$http_code" -lt 300 ]; then
        echo -e "  ${GREEN}✓ Success ($http_code)${NC}"
    else
        echo -e "  ${RED}✗ Failed ($http_code)${NC}"
        echo "  Response: $body"
    fi
    echo ""
}

echo "📋 Menu Endpoints"
echo "-----------------"
test_endpoint "GET" "/menu" "" "Get all menu items"
test_endpoint "GET" "/menu/1" "" "Get menu item by ID"
test_endpoint "POST" "/menu" '{
    "name": "Test Latte",
    "description": "A test latte",
    "price": 5.99,
    "category": "Coffee",
    "tags": ["hot", "test"],
    "is_available": true
}' "Create new menu item"

echo "📦 Inventory Endpoints"
echo "----------------------"
test_endpoint "GET" "/inventory" "" "Get all inventory"
test_endpoint "GET" "/inventory/1" "" "Get inventory item by ID"
test_endpoint "GET" "/inventory/getLeftOvers?sortBy=quantity&page=1&pageSize=5" "" "Get paginated leftovers"
test_endpoint "POST" "/inventory" '{
    "name": "Test Ingredient",
    "quantity": 100,
    "unit": "g"
}' "Create inventory item"

echo "🛒 Order Endpoints"
echo "------------------"
test_endpoint "GET" "/orders" "" "Get all orders"
test_endpoint "GET" "/orders/1" "" "Get order by ID"
test_endpoint "POST" "/orders" '{
    "customer_name": "Test Customer",
    "items": [
        {
            "menu_item_id": 1,
            "quantity": 2,
            "price_at_order": 3.00
        }
    ]
}' "Create new order"

echo "📊 Report Endpoints"
echo "-------------------"
test_endpoint "GET" "/reports/total-sales" "" "Get total sales"
test_endpoint "GET" "/reports/popular-items" "" "Get popular items"
test_endpoint "GET" "/reports/search?q=coffee" "" "Full-text search"
test_endpoint "GET" "/orders/numberOfOrderedItems?startDate=2024-01-01&endDate=2024-12-31" "" "Get ordered items count"
test_endpoint "GET" "/orderedItemsByPeriod?period=month&year=2024" "" "Get items by period"

echo "🎯 Batch Processing"
echo "-------------------"
test_endpoint "POST" "/orders/batch-process" '{
    "orders": [
        {
            "customer_name": "Batch Customer 1",
            "items": [
                {
                    "menu_item_id": 1,
                    "quantity": 1,
                    "price_at_order": 3.00
                }
            ]
        },
        {
            "customer_name": "Batch Customer 2",
            "items": [
                {
                    "menu_item_id": 4,
                    "quantity": 2,
                    "price_at_order": 5.50
                }
            ]
        }
    ]
}' "Batch process orders"

echo "================================"
echo "✅ All tests completed!"
echo ""
echo "To run this script:"
echo "  1. Make sure Docker is running: docker-compose up"
echo "  2. Make script executable: chmod +x test_api.sh"
echo "  3. Run tests: ./test_api.sh"
