The **Frappuccino** project is an advanced cafe order management system built with **Go** and PostgreSQL. This system manages complex drink orders, customer profiles, and dynamic drink recipes. The project has been enhanced with PostgreSQL for scalable data storage and advanced querying capabilities. Below is a summary that combines both the **Frappuccino** cafe system and the PostgreSQL migration with necessary functionalities:

---

# **Frappuccino** - Cafe Order Management System with PostgreSQL Integration

## **Overview**
**Frappuccino** is a backend system designed to manage a cafe’s complex drink orders, customization options, and customer preferences. The application leverages a **RESTful API** to handle intricate order operations, enhanced with PostgreSQL for scalable and relational data management. The system supports dynamic pricing, drink recipe management, customer profile management, and provides detailed sales analytics.

## **Key Features**
* **Order Customization**: Create, modify, and manage detailed drink orders with multiple customization options.
* **Customer Profile Management**: Track and store customer preferences, loyalty information, and order history.
* **Drink Recipe Management**: Add, update, and manage complex drink recipes with multiple ingredient variations.
* **Pricing Calculation**: Dynamic pricing based on drink customizations and size options.
* **Sales Analytics**: Generate reports on popular drinks, customization trends, and customer preferences.
* **Full-Text Search**: Search for items and orders using partial matching.
* **Order Lifecycle**: Track order statuses, including order state history and price changes.
* **Inventory Management**: Handle inventory levels and track ingredient usage.
* **Logging**: Comprehensive logging of order events, errors, and system activities.

## **Architecture**
The system follows a **three-layer architecture**:
1. **Handlers**: Manage HTTP requests and responses.
2. **Services**: Contain core business logic and order processing.
3. **Repositories**: Interact with PostgreSQL for data storage and retrieval.

The system is containerized using Docker, allowing it to run both the **API server** and the **PostgreSQL database** in separate containers.

## **Project Structure**
```text
frappuccino/
├── cmd
│   └── main.go
├── docker-compose.yaml
├── Dockerfile
├── erd.png
├── go.mod
├── go.sum
├── init.sql
├── insert.sql
├── internal
│   ├── dal
│   │   ├── inventory_repository.go
│   │   ├── menu_repository.go
│   │   ├── order_repository.go
│   │   └── report_repository.go
│   ├── db
│   │   └── conn_psql.go
│   ├── errorHandle
│   │   └── errors.go
│   ├── handler
│   │   ├── handler.go
│   │   ├── inventory_handler.go
│   │   ├── menu_handler.go
│   │   ├── order_handler.go
│   │   ├── report_handler.go
│   │   └── utils
│   │       ├── convert_month.go
│   │       └── utils_handler.go
│   └── service
│       ├── inventory_service.go
│       ├── menu_service.go
│       ├── order_service.go
│       └── report_service.go
├── models
│   ├── inventory_item.go
│   ├── menu_item.go
│   ├── order.go
│   ├── report_period.go
│   └── report_search.go
├── pgadmin_how_to use.md
└── README.md
```

## **API Endpoints**

### **Orders**
- `POST /orders`: Create a new order.
- `GET /orders`: Retrieve all orders.
- `GET /orders/{id}`: Retrieve a specific order by ID.
- `PUT /orders/{id}`: Update an existing order.
- `DELETE /orders/{id}`: Delete an order.
- `POST /orders/{id}/close`: Close an order.

### **Menu Items**
- `POST /menu`: Add a new menu item.
- `GET /menu`: Retrieve all menu items.
- `GET /menu/{id}`: Retrieve a specific menu item.
- `PUT /menu/{id}`: Update a menu item.
- `DELETE /menu/{id}`: Delete a menu item.

### **Inventory**
- `POST /inventory`: Add a new inventory item.
- `GET /inventory`: Retrieve all inventory items.
- `GET /inventory/{id}`: Retrieve a specific inventory item.
- `PUT /inventory/{id}`: Update an inventory item.
- `DELETE /inventory/{id}`: Delete an inventory item.

### **Reports**
- `GET /reports/total-sales`: Total sales for a period.
- `GET /reports/popular-items`: List of popular menu items.
- `GET /orders/numberOfOrderedItems`: Get ordered items by quantity in a time period.
- `GET /reports/search`: Search through orders, menu items, and customers with ranking.
- `GET /reports/orderedItemsByPeriod`: Get ordered items by day/month.

### **New Features**
- **Get Leftovers**: `GET /inventory/getLeftOvers`: Get inventory leftovers with sorting and pagination.
- **Bulk Order Processing**: `POST /orders/batch-process`: Process multiple orders while maintaining inventory consistency.

## **Database Design (PostgreSQL)**
The PostgreSQL migration allows the system to scale efficiently. Here is a breakdown of the core tables and their relationships:

### **Core Tables**

1. **orders**
    - Tracks main order information, statuses, customer links, and timestamps.
2. **order_items**
    - Links orders to menu items with quantity, pricing, and customizations.
3. **menu_items**
    - Contains menu item details, pricing, categories, and linked ingredients.
4. **menu_item_ingredients**
    - Junction table for menu items and ingredients, storing quantities.
5. **inventory**
    - Tracks ingredients, their stock levels, unit types, and reordering needs.
6. **order_status_history**
    - Tracks changes to order statuses (e.g., "accepted", "closed").
7. **price_history**
    - Records changes to menu item prices for historical analysis.
8. **inventory_transactions**
    - Tracks ingredient usage and stock movements for inventory management.

### **Special Data Types**
- **JSONB**: Used for complex data like customizations, special order instructions, and customer preferences.
- **Arrays**: For tracking multiple allergen information, ingredient substitutions, and order statuses.
- **ENUMs**: For fixed sets like order status, payment methods, item sizes, and staff roles.
- **Timestamp with Time Zone**: To track order creation dates, inventory updates, and price changes.

## **Database Initialization (init.sql)**

The `init.sql` file contains SQL statements to:
- **Create Types**: ENUMs and composite types for various fields.
- **Create Tables**: All core tables and junction tables with constraints and relationships.
- **Indexes**: At least two indexes per table, including full-text search indexes and composite indexes.
- **Mock Data**: Data inserts for testing the system’s functionality (orders, menu items, inventory, price history, etc.).



## **Running the Application**
To run the project with Docker:
1. Clone the repository and navigate to the project folder:
```bash
git clone git@git.platform.alem.school:aljambul/frappuccino.git
cd frappuccino
```
2. Ensure `init.sql` is placed in the root folder.
3. Start the application with Docker Compose:
```bash
docker-compose up
```
This will bring up both the **API server** and the **PostgreSQL database**.

The API will be available at **localhost:8080**.

## **Testing and Validation**
The mock data and test cases will allow you to validate:
- Full-text search functionality
- Date range queries for sales and popular items
- Order status transitions
- Inventory consistency during batch processing

## **Error Handling**
* **400 Bad Request**: Invalid input or customization.
* **404 Not Found**: Resource not found.
* **422 Unprocessable Entity**: Validation errors.
* **500 Internal Server Error**: Unexpected system failures.

## **Security Considerations**
- Input validation and sanitization on all endpoints.
- Basic rate-limiting to prevent abuse.
- Logging critical events.

## **License**
This project is licensed under the **MIT License**.

---

By combining both the **Frappuccino** system with PostgreSQL, you ensure a more robust, scalable, and maintainable system that is ready to handle complex customer orders, dynamic menu items, and real-time inventory management while providing powerful querying and reporting capabilities.