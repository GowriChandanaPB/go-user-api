# Go User API

A simple REST API built with **Go**, **Fiber**, and **PostgreSQL** to manage users.  
It supports basic CRUD operations and calculates user age from date of birth.

---

## Requirements

- Go (1.20+)
- PostgreSQL
- sqlc

---

## Setup

1. Clone the repository

```bash
git clone https://github.com/GowriChandanaPB/go-user-api.git
cd go-user-api

2. Create Database

sql
Copy code
CREATE DATABASE user_db;

3. Set Environment Variable

Windows (PowerShell)
powershell
Copy code
$env:DATABASE_URL="postgres://username:password@localhost:5432/user_db?sslmode=disable"

Linux / macOS
bash
Copy code
export DATABASE_URL="postgres://username:password@localhost:5432/user_db?sslmode=disable"

4. Generate SQL Code

bash
Copy code
sqlc generate

Run the Application
bash
Copy code
go run cmd/server/main.go
Server runs at:

arduino
Copy code
http://localhost:8080
API Endpoints

Create User

POST /users
Request Body:

json
Copy code
{
  "name": "Alice",
  "dob": "1990-05-10"
}
Get User by ID
GET /users/{id}
Example:
bash
Copy code
GET /users/1
List Users
GET /users

Update User

PUT /users/{id}
Request Body:

json
Copy code
{
  "name": "Alice Updated",
  "dob": "1990-05-10"
}

Delete User
DELETE /users/{id}

Notes
Date format for dob must be YYYY-MM-DD
Age is calculated dynamically
Middleware is used for request ID and logging