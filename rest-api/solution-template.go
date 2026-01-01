// Package main contains the implementation for Challenge 9: RESTful Book Management API
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"
)

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid format")
)

// Book represents a book in the database
type Book struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Author        string `json:"author"`
	PublishedYear int    `json:"published_year"`
	ISBN          string `json:"isbn"`
	Description   string `json:"description"`
}

// BookRepository defines the operations for book data access
type BookRepository interface {
	GetAll() ([]*Book, error)
	GetByID(id string) (*Book, error)
	Create(book *Book) error
	Update(id string, book *Book) error
	Delete(id string) error
	SearchByAuthor(author string) ([]*Book, error)
	SearchByTitle(title string) ([]*Book, error)
}

// InMemoryBookRepository implements BookRepository using in-memory storage
type InMemoryBookRepository struct {
	books map[string]*Book
	mu    sync.RWMutex
}

// NewInMemoryBookRepository creates a new in-memory book repository
func NewInMemoryBookRepository() BookRepository {
	return &InMemoryBookRepository{
		books: make(map[string]*Book),
	}
}

// Implement BookRepository methods for InMemoryBookRepository
func (r *InMemoryBookRepository) GetAll() ([]*Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	books := []*Book{}
	for _, b := range r.books {
		books = append(books, b)
	}

	return books, nil
}

func (r *InMemoryBookRepository) GetByID(id string) (*Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	book, exists := r.books[id]
	if !exists {
		return nil, ErrNotFound
	}

	return book, nil
}

func (r *InMemoryBookRepository) Create(book *Book) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.books[book.ID] = book

	return nil
}

func (r *InMemoryBookRepository) Update(id string, book *Book) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	book, exists := r.books[id]
	if !exists {
		return ErrNotFound
	}

	r.books[id] = book

	return nil
}

func (r *InMemoryBookRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.books[id]
	if !exists {
		return ErrNotFound
	}

	delete(r.books, id)

	return nil
}

func (r *InMemoryBookRepository) SearchByAuthor(author string) ([]*Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	books := []*Book{}
	for _, b := range r.books {
		if strings.Contains(strings.ToLower(b.Author), strings.ToLower(author)) {
			books = append(books, b)
		}
	}

	return books, nil
}

func (r *InMemoryBookRepository) SearchByTitle(title string) ([]*Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	books := []*Book{}
	for _, b := range r.books {
		if strings.Contains(strings.ToLower(b.Title), strings.ToLower(title)) {
			books = append(books, b)
		}
	}

	return books, nil
}

// BookService defines the business logic for book operations
type BookService interface {
	GetAllBooks() ([]*Book, error)
	GetBookByID(id string) (*Book, error)
	CreateBook(book *Book) error
	UpdateBook(id string, book *Book) error
	DeleteBook(id string) error
	SearchBooksByAuthor(author string) ([]*Book, error)
	SearchBooksByTitle(title string) ([]*Book, error)
}

// DefaultBookService implements BookService
type DefaultBookService struct {
	repo BookRepository
}

// NewBookService creates a new book service
func NewBookService(repo BookRepository) BookService {
	return &DefaultBookService{
		repo: repo,
	}
}

// Implement BookService methods for DefaultBookService
func (s *DefaultBookService) GetAllBooks() ([]*Book, error) {
	return s.repo.GetAll()
}

func (s *DefaultBookService) GetBookByID(id string) (*Book, error) {
	return s.repo.GetByID(id)
}

func (s *DefaultBookService) CreateBook(book *Book) error {
	if err := s.validateBook(book); err != nil {
		return err
	}

	book.ID = uuid.New().String()

	return s.repo.Create(book)
}

func (s *DefaultBookService) UpdateBook(id string, book *Book) error {
	return s.repo.Update(id, book)
}

func (s *DefaultBookService) DeleteBook(id string) error {
	return s.repo.Delete(id)
}

func (s *DefaultBookService) SearchBooksByAuthor(author string) ([]*Book, error) {
	if author == "" {
		return nil, ErrInvalid
	}
	return s.repo.SearchByAuthor(author)
}

func (s *DefaultBookService) SearchBooksByTitle(title string) ([]*Book, error) {
	if title == "" {
		return nil, ErrInvalid
	}
	return s.repo.SearchByTitle(title)
}

func (s *DefaultBookService) validateBook(book *Book) error {
	if book == nil {
		return errors.New("book can't be empty")
	}

	if book.Title == "" {
		return errors.New("title can't be empty")
	}

	if book.Author == "" {
		return errors.New("author can't be empty")
	}

	if book.PublishedYear < 0 {
		return errors.New("invalid published year")
	}

	if book.ISBN == "" {
		return errors.New("isbn can't be empty")
	}

	if book.Description == "" {
		return errors.New("description can't be empty")
	}
	return nil
}

// BookHandler handles HTTP requests for book operations
type BookHandler struct {
	Service BookService
}

// NewBookHandler creates a new book handler
func NewBookHandler(service BookService) *BookHandler {
	return &BookHandler{
		Service: service,
	}
}

func (h *BookHandler) GetBooks(w http.ResponseWriter, r *http.Request) {
	books, err := h.Service.GetAllBooks()
	if err != nil {
		writeJsonError(w, http.StatusInternalServerError, "failed to get books")
		return
	}
	okJson(w, books)
}

func (h *BookHandler) GetBookByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/books/")

	book, err := h.Service.GetBookByID(id)
	if err != nil {
		writeJsonError(w, http.StatusNotFound, "failed to get book")
		return
	}

	fmt.Println("XXX GetBookByID ", id)
	okJson(w, book)
}

func (h *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var book Book

	err := json.NewDecoder(r.Body).Decode(&book)
	defer r.Body.Close()
	if err != nil {
		writeJsonError(w, http.StatusBadRequest, "invalid book request")
		return
	}

	if err := h.Service.CreateBook(&book); err != nil {
		writeJsonError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJsonResponse(w, http.StatusCreated, book)
}

func (h *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/books/")
	var book Book

	err := json.NewDecoder(r.Body).Decode(&book)
	defer r.Body.Close()
	if err != nil {
		writeJsonError(w, http.StatusBadRequest, "invalid book request")
		return
	}

	if err := h.Service.UpdateBook(id, &book); err != nil {
		writeJsonError(w, http.StatusNotFound, "failed to get book")
		return
	}

	okJson(w, book)
}

func (h *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/books/")

	if err := h.Service.DeleteBook(id); err != nil {
		writeJsonError(w, http.StatusNotFound, "failed to get book")
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *BookHandler) SearchByAuthor(w http.ResponseWriter, r *http.Request) {
	author := r.URL.Query().Get("author")

	books, err := h.Service.SearchBooksByAuthor(author)
	if err != nil {
		if err == ErrNotFound {
			writeJsonError(w, http.StatusNotFound, "failed to get book")
			return
		}
		writeJsonError(w, http.StatusInternalServerError, "failed to search books")
		return
	}

	okJson(w, books)
}

func (h *BookHandler) SearchByTitle(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Query().Get("title")

	books, err := h.Service.SearchBooksByTitle(title)
	if err != nil {
		if err == ErrNotFound {
			writeJsonError(w, http.StatusNotFound, "failed to get book")
			return
		}
		writeJsonError(w, http.StatusInternalServerError, "failed to search books")
		return
	}

	okJson(w, books)
}

// HandleBooks processes the book-related endpoints
func (h *BookHandler) HandleBooks(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	case r.Method == http.MethodGet && path == "/api/books":
		h.GetBooks(w, r)
		return
	case r.Method == http.MethodPost && path == "/api/books":
		h.CreateBook(w, r)
		return
	case r.Method == http.MethodGet && path == "/api/books/search":
		if r.URL.Query().Has("author") {
			h.SearchByAuthor(w, r)
			return
		}
		if r.URL.Query().Has("title") {
			h.SearchByTitle(w, r)
			return
		}
		writeJsonError(w, http.StatusBadRequest, "missing search query")
		return
	case strings.HasPrefix(path, "/api/books/"):
		switch r.Method {
		case http.MethodGet:
			h.GetBookByID(w, r)
			return
		case http.MethodPut:
			h.UpdateBook(w, r)
			return
		case http.MethodDelete:
			h.DeleteBook(w, r)
			return
		}
	}

	writeJsonError(w, http.StatusNotFound, "not found")
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	StatusCode int    `json:"-"`
	Error      string `json:"error"`
}

// Helper functions
func writeJsonResponse(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func writeJsonError(w http.ResponseWriter, statusCode int, error string) {
	response := ErrorResponse{
		StatusCode: statusCode,
		Error:      error,
	}
	writeJsonResponse(w, statusCode, response)
}

func okJson(w http.ResponseWriter, data any) {
	writeJsonResponse(w, http.StatusOK, data)
}

func main() {
	// Initialize the repository, service, and handler
	repo := NewInMemoryBookRepository()
	service := NewBookService(repo)
	handler := NewBookHandler(service)

	// Create a new router and register endpoints
	http.HandleFunc("/api/books", handler.HandleBooks)
	http.HandleFunc("/api/books/", handler.HandleBooks)

	// Start the server
	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
