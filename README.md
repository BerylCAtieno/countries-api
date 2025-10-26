# Country Currency & Exchange API

A RESTful API that fetches country data from external APIs, stores it in a MySQL database, and provides CRUD operations.

## Features

- Fetch and cache country data from external APIs
- CRUD operations for country records
- Filter countries by region or currency
- Sort countries by GDP
- Generate and serve summary images
- MySQL database for persistence
- Environment configuration support

## Setup

1. Install Go (1.16 or later)
2. Install MySQL
3. Clone the repository
4. Copy `.env.example` to `.env` and configure your database settings
5. Run database migrations:
   ```bash
   go run main.go
   ```

## API Endpoints

- `POST /countries/refresh` - Fetch all countries and exchange rates
- `GET /countries` - Get all countries (supports filters)
  - Query params:
    - `region=Africa` - Filter by region
    - `currency=USD` - Filter by currency
    - `sort=gdp_desc` - Sort by GDP
- `GET /countries/:name` - Get one country by name
- `DELETE /countries/:name` - Delete a country
- `GET /status` - Show total countries and last refresh
- `GET /countries/image` - Get summary image

## Error Handling

The API returns consistent JSON error responses:

- 404 → `{ "error": "Country not found" }`
- 400 → `{ "error": "Validation failed" }`
- 500 → `{ "error": "Internal server error" }`
- 503 → `{ "error": "External data source unavailable" }`

## Configuration

Environment variables (in `.env`):
- `PORT` - Server port (default: 8080)
- `DATABASE_URL` - MySQL connection string

## Dependencies

- GORM - ORM library
- godotenv - Environment configuration
- gg - Image generation