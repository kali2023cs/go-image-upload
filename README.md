# Basic File Upload API

A clean and simple File Upload API built with Go and Gin. This project demonstrates core concepts of handling multi-part form data, local storage, and image optimization.

## Concepts Covered

- **⭐ HTTP Multi-part Upload**: Handling `multipart/form-data` requests.
- **⭐ Server-side Handling**: Extracting files and metadata from the request context.
- **⭐ Local Storage**: Saving files directly to the server's filesystem.
- **⭐ File Validation**: Implementing strict checks for file types (JPG, PNG, WebP) and size limits.
- **⭐ Simple Retrieval**: Static file serving to view/download uploaded assets.
- **⭐ Image Processing**: Automatic resizing and high-quality compression.

## Project Structure

```text
go-image-upload/
├── cmd/
│   └── server/          # Entry point
├── internal/
│   ├── config/          # Configuration loading
│   ├── handlers/        # Upload & Health handlers
│   ├── services/        # Local Storage & Image Processing
│   └── utils/           # Response utilities
├── uploads/             # local storage directory (auto-created)
├── .env                 # Environment variables
└── go.mod               # Dependencies
```

## Setup

1.  **Clone the repository**.
2.  **Install dependencies**:
    ```bash
    go mod tidy
    ```
3.  **Run the server**:
    ```bash
    go run cmd/server/main.go
    ```

## API Endpoints

### 1. Upload File
- **URL**: `POST /api/v1/upload`
- **Body**: `file` (Form Data)
- **Response**: Returns the URL to view the uploaded and processed image.

### 2. View File
- **URL**: `http://localhost:8080/uploads/<filename>`
- **Description**: Direct access to the saved file.

### 3. Health Check
- **URL**: `GET /api/v1/health`

## Environment Variables (.env)
```env
PORT=8080
UPLOAD_DIR=./uploads
MAX_UPLOAD_SIZE=5  # MB
```
