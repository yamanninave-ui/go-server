package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type ChatRequest struct {
	Message string `json:"message"`
	History []struct {
		Sender string `json:"sender"`
		Text   string `json:"text"`
	} `json:"history"`
}

type ChatResponse struct {
	Reply string `json:"reply"`
}

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	e.POST("/chat", func(c echo.Context) error {
		req := new(ChatRequest)
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
		}

		resp := Blog{
			Title: "John Doe is here again. " + req.Message,
			Model: "AI bot",
			Content: []Content{
				{Type: "text", Value: req.Message + ": This is a sample blog post. dgrgfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
				{Type: "image", Value: "https://www.w3schools.com/bootstrap5/cinqueterre.jpg"},
				{Type: "text", Value: " Open your browser to the local dev URL Vite printed in the terminal (commonly http://127.0.0.1:5173 or http://localhost:5173). Check the terminal where the server is running for the exact URL. gfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
				{Type: "text", Value: req.Message + ": This is a sample blog post. dgrgfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
				{Type: "image", Value: "https://www.w3schools.com/bootstrap5/sanfran.jpg"},
				{Type: "text", Value: " Open your browser to the local dev URL Vite printed in the terminal (commonly http://127.0.0.1:5173 or http://localhost:5173). Check the terminal where the server is running for the exact URL. gfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
				{Type: "text", Value: "This is a sample blog post. dgrgfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
				{Type: "image", Value: "http://example.com/image.jpg"},
				{Type: "text", Value: " Open your browser to the local dev URL Vite printed in the terminal (commonly http://127.0.0.1:5173 or http://localhost:5173). Check the terminal where the server is running for the exact URL. gfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
			},
			Tags: []string{"sample", "blog", "post"},
		}

		// resp := "dhfhdfjklkl"
		return c.JSON(http.StatusOK, resp)
	})

	// Save request body to a .txt file and return it
	e.POST("/save", func(c echo.Context) error {
		// read raw request body
		body, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "failed to read request body"})
		}

		// ensure data directory exists
		// dir := "/home/app/appdata"
		dir := "/opt/data/appdata"

		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Println("Error creating directory:", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create data dir"})
		}

		log.Println("Created", dir, " and writing ", body)

		// create filename with timestamp
		filename := fmt.Sprintf("request.txt")
		filePath := filepath.Join(dir, filename)

		if err := os.WriteFile(filePath, body, 0o644); err != nil {
			log.Println("Error writing file:", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to write file"})
		}
		// os.ReadFile(filePath)

		// return file as attachment
		return c.Attachment(filePath, filename)
	})

	// Save request body to a .txt file and return it
	e.POST("/return", func(c echo.Context) error {

		dir := "/opt/data/appdata"

		filename := fmt.Sprintf("request.txt")
		filePath := filepath.Join(dir, filename)

		// return file as attachment
		return c.Attachment(filePath, filename)
	})

	// Read port from environment variable `PORT`, default to 3000
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	addr := fmt.Sprintf(":%s", port)
	e.Logger.Infof("starting YN server on %s", addr)
	e.Logger.Fatal(e.Start(addr))
}

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

/*
{	"model": "gemini-3-pro-preview",

		"metadata": { "raw":""},
	    "title": "String",
	    "content": [
	    {"type": "image", "value": "url"},
	    {"type": "text", "value": "data"},
	    {"type": "text", "value": "data"}
	    ],
	    "tags": "Array of strings"
	}
*/
type Blog struct {
	Title    string    `json:"title"`
	Content  []Content `json:"content"`
	Model    string    `json:"model"`
	Metadata Metadata  `json:"metadata"`
	Tags     []string  `json:"tags"`
}

// Metadata represents the nested "metadata" object
type Metadata struct {
	Raw string `json:"raw"`
}

// Content represents items within the "content" array
type Content struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// BlogResponse handles requests to the /user endpoint.
func BlogResponse(w http.ResponseWriter, r *http.Request) {
	// Create an instance of the User struct.
	user := Blog{
		Title: "John Doe is here again",
		Content: []Content{
			{Type: "text", Value: "This is a sample blog post. dgrgfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
			{Type: "image", Value: "http://example.com/image.jpg"},
			{Type: "text", Value: " Open your browser to the local dev URL Vite printed in the terminal (commonly http://127.0.0.1:5173 or http://localhost:5173). Check the terminal where the server is running for the exact URL. gfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
			{Type: "text", Value: "This is a sample blog post. dgrgfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
			{Type: "image", Value: "http://example.com/image.jpg"},
			{Type: "text", Value: " Open your browser to the local dev URL Vite printed in the terminal (commonly http://127.0.0.1:5173 or http://localhost:5173). Check the terminal where the server is running for the exact URL. gfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
			{Type: "text", Value: "This is a sample blog post. dgrgfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
			{Type: "image", Value: "http://example.com/image.jpg"},
			{Type: "text", Value: " Open your browser to the local dev URL Vite printed in the terminal (commonly http://127.0.0.1:5173 or http://localhost:5173). Check the terminal where the server is running for the exact URL. gfffffffffffffgdfdfdfdfdfdfdfdfr r rgrgefgdfdf            dfgdf"},
		},
		Tags: []string{"sample", "blog", "post"},
	}

	// Set the Content-Type header to indicate a JSON response.
	w.Header().Set("Content-Type", "application/json")

	// Encode the user struct to JSON and write it to the response writer.
	err := json.NewEncoder(w).Encode(user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
