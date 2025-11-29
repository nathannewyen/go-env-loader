# go-env-loader

A simple and lightweight environment variable loader for Go applications.

## Features

- Load variables from `.env` files
- Type-safe getters (string, int, bool, float64)
- Default value support
- Required variable validation
- Custom error types

## Installation

```bash
go get github.com/nathannewyen/go-env-loader
```

## Usage

### Load .env file

```go
import "github.com/nathannewyen/go-env-loader/env"

// Load from .env file
env.Load(".env")

// Load from custom path
env.Load("config/.env.production")
```

### Get variables

```go
// Simple get
value := env.Get("DATABASE_URL")

// Get with default
port := env.GetWithDefault("PORT", "3000")

// Get as integer with default
portInt := env.GetIntWithDefault("PORT", 8080)

// Get as boolean with default
debug := env.GetBoolWithDefault("DEBUG", false)

// Required (returns error if not set)
apiKey, err := env.GetRequired("API_KEY")
```

### Validate required variables

```go
required := env.RequiredKeys{"DATABASE_URL", "API_KEY", "SECRET"}
missing := env.Validate(required)

if len(missing) > 0 {
    log.Fatalf("Missing: %v", missing)
}
```

### .env file format

```env
# Database configuration
DATABASE_URL=postgres://localhost/mydb
PORT=5432

# API settings
API_KEY="your-secret-key"
DEBUG=true
```

## License

MIT
