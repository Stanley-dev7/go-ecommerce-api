# Go E-commerce REST API

A production-style RESTful E-commerce Backend API built with **Go (Golang)** and **PostgreSQL**.

This project demonstrates backend development concepts including authentication, authorization, shopping cart management, order processing, database transactions, and role-based access control.


# Features

## Authentication

* User Registration
* User Login
* JWT Authentication
* Password Hashing with bcrypt

## Authorization

* Customer Role
* Admin Role
* Protected Routes
* Admin-only Endpoints

## Products

* Create Product
* View Products
* View Product by ID
* Product Stock Management

## Shopping Cart

* Add Items
* View Cart
* Remove Items

## Orders

* Checkout
* Order History
* Order Items
* Order Status

## Admin

* View All Orders
* Update Order Status


# 🛠 Tech Stack

* Go (Golang)
* Gorilla Mux
* PostgreSQL
* JWT Authentication
* bcrypt Password Hashing


# Project Structure

```
ecommerce-api
│
├── config
├── database
├── handlers
├── middleware
├── migrations
├── models
├── repositories
├── routes
├── services
├── utils
│
├── go.mod
├── go.sum
├── main.go
└── README.md
```

# Environment Variables

Create a `.env` file with:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=ecommerce

JWT_SECRET=your_secret_key
```

#  Running the Project

Clone the repository:

```bash
git clone https://github.com/YOUR_USERNAME/go-ecommerce-api.git
```

Move into the project:

```bash
cd go-ecommerce-api
```

Install dependencies:

```bash
go mod tidy
```

Run the server:

```bash
go run .
```

# API Endpoints

## Authentication

| Method | Endpoint        |
| ------ | --------------- |
| POST   | `/api/register` |
| POST   | `/api/login`    |

## Products

| Method | Endpoint                  |
| ------ | ------------------------- |
| GET    | `/api/products`           |
| GET    | `/api/products/{id}`      |
| POST   | `/api/products` *(Admin)* |

## Cart

| Method | Endpoint         |
| ------ | ---------------- |
| POST   | `/api/cart`      |
| GET    | `/api/cart`      |
| DELETE | `/api/cart/{id}` |

## Orders

| Method | Endpoint               |
| ------ | ---------------------- |
| POST   | `/api/orders/checkout` |
| GET    | `/api/orders`          |

## Admin

| Method | Endpoint                 |
| ------ | ------------------------ |
| GET    | `/api/admin/orders`      |
| PATCH  | `/api/admin/orders/{id}` |



# Completed Features

* JWT Authentication
* Role-Based Authorization
* Shopping Cart
* Checkout Transaction
* Inventory Management
* Order Management
* PostgreSQL Integration
* Repository Pattern
* Service Layer Architecture
* Middleware
* RESTful API Design

# Experince gained

Through this project I gained practical experience with:

* Building REST APIs in Go
* Layered Architecture
* PostgreSQL Integration
* Database Transactions
* JWT Authentication
* Role-Based Authorization
* Backend Best Practices

# Roadmap

* Product Categories
* Product Images
* Pagination
* Search & Filtering
* Payment Gateway Integration
* Email Notifications
* Docker Support
* Unit Testing
* Swagger API Documentation
* CI/CD Pipeline


##  Author

**Stanley Atulegwu**
Backend Developer specializing in Go (Golang) and REST API development. Passionate about building clean, scalable backend applications and continuously improving software engineering skills.
