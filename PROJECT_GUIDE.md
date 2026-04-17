# 🚀 Basic File Upload API: Local Storage & Image Optimization

Welcome to the **Basic File Upload API** project! This repository is designed to teach you the fundamentals of handling file uploads in **Go** using the **Gin** framework. You will learn how to securely process, optimize, and serve images directly from your server's local filesystem.

---

## 🏗️ Integrated Technologies & Concepts

-   **HTTP Multipart Uploads**: Efficiently receiving files via `multipart/form-data`.
-   **Local Storage**: Managing directories and files on the server using the `os` and `filepath` packages.
-   **Image Processing**: Using the `imaging` library for high-quality Lanczos resizing.
-   **Compression**: Encoding images into optimized JPEGs to save storage and bandwidth.
-   **Static Serving**: Configuring Gin to serve local assets directly to the browser.
-   **Security Validation**: Implementing size limits and MIME-type filtering.

---

## 🔄 The Full Flow: Step-by-Step Logic

### 1. Configuration Engine (`internal/config/config.go`)
-   **Dynamic Limits**: Loads `MAX_UPLOAD_SIZE` and `UPLOAD_DIR` from the `.env` file.
-   **Safety**: Defaults to conservative values (5MB) if no configuration is provided.

### 2. High-Performance Processing (`internal/services/image_service.go`)
-   **Resize Logic**: Uses the Lanczos algorithm to maintain professional sharpness while shrinking dimensions.
-   **Post-Processing**: Converts all incoming formats (PNG, WebP) into optimized JPEGs with 85% quality—the "sweet spot" for web performance.

### 3. File System Abstraction (`internal/services/storage_service.go`)
-   **Auto-Provisioning**: Automatically creates the upload directory if it’s missing.
-   **Disk I/O**: Efficiently streams processed image buffers to permanent storage using `io.Copy`.

### 4. API Handling & Validation (`internal/handlers/image_handler.go`)
-   **Type Guarding**: Inspects file extensions to block non-image uploads.
-   **Unique Naming**: Uses UUIDs for filenames to prevent "Overwriting" if two users upload files with the same name (e.g., `image.jpg`).
-   **URL Generation**: Dynamically constructs the retrieval URL so the client knows where to find the file.

### 5. Static Delivery (`cmd/server/main.go`)
-   **Static Routing**: Maps a URL path (e.g., `/uploads`) directly to a folder on your disk.
-   **Middleware**: Injects a `MaxBytesReader` to stop large uploads before they consume server memory.

---

## 🎓 Go Backend Interview Questions & Answers

### 🟢 Level 1: File Upload Basics
1.  **How do you retrieve a single file from a Gin request?**
    *   *Answer:* Using `c.FormFile("key")`. This returns a `*multipart.FileHeader` which contains the filename, size, and header data.
2.  **What is the purpose of `router.Static("/path", "./dir")`?**
    *   *Answer:* It tells Gin to act as a web server for that specific directory. Any file placed in `./dir` can be accessed via `http://server/path/...`.

### 🟡 Level 2: Optimization & Security
3.  **Why should you always rename files uploaded by users?**
    *   *Answer:* To prevent **Collision** (two users uploading `photo.jpg`) and **Path Traversal Attacks** (where a user names a file `../../etc/passwd` to try and overwrite system files).
4.  **Why is server-side image resizing important?**
    *   *Answer:* Users often upload huge 10MB+ photos. Serving these directly to other users wastes bandwidth and slows down your website. Resizing to a standard width (like 1200px) solves this.

### 🔴 Level 3: Advanced Handling
5.  **How do you limit the maximum upload size globally in Go?**
    *   *Answer:* By wrapping the request body with `http.MaxBytesReader`. This ensures that as soon as the limit is hit, the connection is closed, protecting the server from "Denial of Service" (DoS) attacks.
6.  **What is the difference between `c.SaveUploadedFile` and `io.Copy`?**
    *   *Answer:* `c.SaveUploadedFile` is a shorthand for saving the raw uploaded file directly to disk. `io.Copy` is used when you need to process the file in memory (like resizing) and then save the modified result.

---

## 🛠️ Project Checklist
- [x] Initialize Go module and Gin/Imaging dependencies.
- [x] Create a flexible configuration loader for `.env` variables.
- [x] Implement a Local Storage service with auto-directory creation.
- [x] Build an Image Service for Lanczos resizing and JPEG compression.
- [x] Set up strict file type and size validation middleware.
- [x] Configure static route serving for the `./uploads` directory.
- [x] Implement UUID-based renaming for file security.
- [x] Document the API endpoints in a Postman collection.
- [x] Build a Command file for easy local development.
