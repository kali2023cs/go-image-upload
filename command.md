# Project: Basic File Upload API
# Commands to manage the project

# 1. Initialize dependencies
go mod tidy

# 2. Build the project (Windows)
go build -o server.exe ./cmd/server/main.go

# 3. Build the project (Linux/Mac)
go build -o server ./cmd/server/main.go

# 4. Run the project directly
go run cmd/server/main.go

# 5. Run the compiled executable
./server.exe

# 6. Clean up uploads directory (caution: deletes all images)
rm -rf ./uploads/*

# 7. Check health
curl http://localhost:8080/api/v1/health
