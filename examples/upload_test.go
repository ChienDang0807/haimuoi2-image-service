package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	// Example: Upload an image
	uploadImage()
	
	// Example: Get image info
	getImageInfo("your-image-id")
	
	// Example: Download image
	downloadImage("your-image-id")
	
	// Example: Resize image
	resizeImage("your-image-id")
}

func uploadImage() {
	// Create a test image file (you would replace this with a real file)
	filePath := "test-image.jpg"
	
	// Open the file
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	// Create a buffer to write our multipart form
	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	// Add the file
	fw, err := w.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		fmt.Printf("Error creating form file: %v\n", err)
		return
	}
	
	if _, err = io.Copy(fw, file); err != nil {
		fmt.Printf("Error copying file: %v\n", err)
		return
	}

	// Add other fields
	w.WriteField("category", "products")
	w.WriteField("tags", "test,example")
	
	// Close the writer
	w.Close()

	// Create the request
	req, err := http.NewRequest("POST", "http://localhost:8091/api/v1/images/upload", &b)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}
	
	req.Header.Set("Content-Type", w.FormDataContentType())

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return
	}

	fmt.Printf("Upload Response: %s\n", string(body))
}

func getImageInfo(imageID string) {
	resp, err := http.Get(fmt.Sprintf("http://localhost:8091/api/v1/images/%s", imageID))
	if err != nil {
		fmt.Printf("Error getting image info: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return
	}

	fmt.Printf("Image Info: %s\n", string(body))
}

func downloadImage(imageID string) {
	resp, err := http.Get(fmt.Sprintf("http://localhost:8091/api/v1/images/%s/download", imageID))
	if err != nil {
		fmt.Printf("Error downloading image: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// Create output file
	file, err := os.Create(fmt.Sprintf("downloaded_%s.jpg", imageID))
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		return
	}
	defer file.Close()

	// Copy response to file
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		fmt.Printf("Error saving file: %v\n", err)
		return
	}

	fmt.Printf("Image downloaded successfully\n")
}

func resizeImage(imageID string) {
	// Create resize request
	resizeData := `{"width": 300, "height": 300, "format": "jpeg"}`
	
	resp, err := http.Post(
		fmt.Sprintf("http://localhost:8091/api/v1/images/%s/resize", imageID),
		"application/json",
		bytes.NewBufferString(resizeData),
	)
	if err != nil {
		fmt.Printf("Error resizing image: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return
	}

	fmt.Printf("Resize Response: %s\n", string(body))
}
