package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// OAuth2Config contains configuration for the OAuth2 server
type OAuth2Config struct {
	// AuthorizationEndpoint is the endpoint for authorization requests
	AuthorizationEndpoint string
	// TokenEndpoint is the endpoint for token requests
	TokenEndpoint string
	// ClientID is the OAuth2 client identifier
	ClientID string
	// ClientSecret is the secret for the client
	ClientSecret string
	// RedirectURI is the URI to redirect to after authorization
	RedirectURI string
	// Scopes is a list of requested scopes
	Scopes []string
}

// OAuth2Server implements an OAuth2 authorization server
type OAuth2Server struct {
	// clients stores registered OAuth2 clients
	clients map[string]*OAuth2ClientInfo
	// authCodes stores issued authorization codes
	authCodes map[string]*AuthorizationCode
	// tokens stores issued access tokens
	tokens map[string]*Token
	// refreshTokens stores issued refresh tokens
	refreshTokens map[string]*RefreshToken
	// users stores user credentials for demonstration purposes
	users map[string]*User
	// mutex for concurrent access to data
	mu sync.RWMutex
}

// OAuth2ClientInfo represents a registered OAuth2 client
type OAuth2ClientInfo struct {
	// ClientID is the unique identifier for the client
	ClientID string
	// ClientSecret is the secret for the client
	ClientSecret string
	// RedirectURIs is a list of allowed redirect URIs
	RedirectURIs []string
	// AllowedScopes is a list of scopes the client can request
	AllowedScopes []string
}

// User represents a user in the system
type User struct {
	// ID is the unique identifier for the user
	ID string
	// Username is the username for the user
	Username string
	// Password is the password for the user (in a real system, this would be hashed)
	Password string
}

// AuthorizationCode represents an issued authorization code
type AuthorizationCode struct {
	// Code is the authorization code string
	Code string
	// ClientID is the client that requested the code
	ClientID string
	// UserID is the user that authorized the client
	UserID string
	// RedirectURI is the URI to redirect to
	RedirectURI string
	// Scopes is a list of authorized scopes
	Scopes []string
	// ExpiresAt is when the code expires
	ExpiresAt time.Time
	// CodeChallenge is for PKCE
	CodeChallenge string
	// CodeChallengeMethod is for PKCE
	CodeChallengeMethod string
}

// Token represents an issued access token
type Token struct {
	// AccessToken is the token string
	AccessToken string
	// ClientID is the client that owns the token
	ClientID string
	// UserID is the user that authorized the token
	UserID string
	// Scopes is a list of authorized scopes
	Scopes []string
	// ExpiresAt is when the token expires
	ExpiresAt time.Time
}

// RefreshToken represents an issued refresh token
type RefreshToken struct {
	// RefreshToken is the token string
	RefreshToken string
	// ClientID is the client that owns the token
	ClientID string
	// UserID is the user that authorized the token
	UserID string
	// Scopes is a list of authorized scopes
	Scopes []string
	// ExpiresAt is when the token expires
	ExpiresAt time.Time
}

// NewOAuth2Server creates a new OAuth2Server
func NewOAuth2Server() *OAuth2Server {
	server := &OAuth2Server{
		clients:       make(map[string]*OAuth2ClientInfo),
		authCodes:     make(map[string]*AuthorizationCode),
		tokens:        make(map[string]*Token),
		refreshTokens: make(map[string]*RefreshToken),
		users:         make(map[string]*User),
	}

	// Pre-register some users
	server.users["user1"] = &User{
		ID:       "user1",
		Username: "testuser",
		Password: "password",
	}

	return server
}

// RegisterClient registers a new OAuth2 client
func (s *OAuth2Server) RegisterClient(client *OAuth2ClientInfo) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if client.ClientID == "" {
		return errors.New("invalid client")
	}

	if _, found := s.clients[client.ClientID]; found {
		return errors.New("client already registered")
	}

	s.clients[client.ClientID] = client

	return nil
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const charsetLength = len(charset)

// GenerateRandomString generates a random string of the specified length
func GenerateRandomString(length int) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	for i := range b {
		b[i] = charset[b[i]%byte(charsetLength)]
	}
	return string(b), nil
}

type AuthorizationRequest struct {
	ResponseType        string
	ClientID            string
	RedirectURI         string
	Scopes              []string
	State               string
	CodeChallenge       string
	CodeChallengeMethod string
}

// HandleAuthorize handles the authorization endpoint
func (s *OAuth2Server) HandleAuthorize(w http.ResponseWriter, r *http.Request) {
	authReq := &AuthorizationRequest{
		ResponseType:        r.URL.Query().Get("response_type"),
		ClientID:            r.URL.Query().Get("client_id"),
		RedirectURI:         r.URL.Query().Get("redirect_uri"),
		Scopes:              strings.Fields(r.URL.Query().Get("scope")),
		State:               r.URL.Query().Get("state"),
		CodeChallenge:       r.URL.Query().Get("code_challenge"),
		CodeChallengeMethod: r.URL.Query().Get("code_challenge_method"),
	}

	if authReq.ResponseType != "code" {
		w.Header().Set("Location", fmt.Sprintf("%s?error=%s&state=%s", authReq.RedirectURI, "unsupported_response_type", authReq.State))
		w.WriteHeader(http.StatusFound)
	}

	s.mu.RLock()
	client, ok := s.clients[authReq.ClientID]
	s.mu.RUnlock()
	if !ok {
		http.Error(w, "invalid_client", http.StatusBadRequest)
		return
	}

	validRedirect := slices.Contains(client.RedirectURIs, authReq.RedirectURI)
	if !validRedirect {
		http.Error(w, "invalid_redirecturi", http.StatusBadRequest)
		return
	}

	for _, scope := range authReq.Scopes {
		validScope := slices.Contains(client.AllowedScopes, scope)
		if !validScope {
			http.Error(w, "invalid_scope", http.StatusBadRequest)
			return
		}
	}

	codeValue, err := GenerateRandomString(32)
	if err != nil {
		http.Error(w, "internal_error", http.StatusInternalServerError)
		return
	}

	code := &AuthorizationCode{
		Code:                codeValue,
		ClientID:            client.ClientID,
		UserID:              "",
		RedirectURI:         authReq.RedirectURI,
		Scopes:              authReq.Scopes,
		ExpiresAt:           time.Now().Add(10 * time.Minute),
		CodeChallenge:       authReq.CodeChallenge,
		CodeChallengeMethod: authReq.CodeChallengeMethod,
	}

	s.mu.Lock()
	s.authCodes[code.Code] = code
	s.mu.Unlock()

	w.Header().Set("Location", fmt.Sprintf("%s?code=%s&state=%s", authReq.RedirectURI, code.Code, authReq.State))
	w.WriteHeader(http.StatusFound)
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

// HandleToken handles the token endpoint
func (s *OAuth2Server) HandleToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid_code", http.StatusBadRequest)
		return
	}
	grantType := r.FormValue("grant_type")
	switch grantType {
	case "authorization_code":
		s.handleAuthorizationCodeGrant(w, r)
	case "refresh_token":
		s.handleRefreshTokenGrant(w, r)
	default:
		http.Error(w, "invalid_code", http.StatusUnauthorized)
	}
}

type errorResponse struct {
	Error       string `json:"error"`
	Description string `json:"error_description"`
}

func jsonError(w http.ResponseWriter, statusCode int, errorText string) {
	res := errorResponse{
		Error:       errorText,
		Description: errorText,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(res)
}

func (s *OAuth2Server) handleAuthorizationCodeGrant(w http.ResponseWriter, r *http.Request) {
	clientID := r.FormValue("client_id")
	clientSecret := r.FormValue("client_secret")
	code := r.FormValue("code")
	codeVerifier := r.FormValue("code_verifier")

	s.mu.RLock()
	authReq, ok := s.authCodes[code]
	client, ok := s.clients[clientID]
	s.mu.RUnlock()

	if !ok {
		jsonError(w, http.StatusUnauthorized, "invalid_code")
		return
	}

	if !ok {
		jsonError(w, http.StatusBadRequest, "invalid_client")
		return
	}

	if clientSecret != client.ClientSecret {
		jsonError(w, http.StatusUnauthorized, "invalid_client")
		return
	}

	if authReq.ClientID != client.ClientID {
		jsonError(w, http.StatusUnauthorized, "invalid_client")
		return
	}

	if time.Now().After(authReq.ExpiresAt) {
		jsonError(w, http.StatusUnauthorized, "expired_code")
		return
	}

	if authReq.CodeChallenge != "" {
		if !VerifyCodeChallenge(codeVerifier, authReq.CodeChallenge, authReq.CodeChallengeMethod) {
			jsonError(w, http.StatusBadRequest, "invalid_grant")
			return
		}
	}

	newAccessToken, newRefreshToken, err := s.generateAccessToken(authReq)
	if err != nil {
		http.Error(w, "internal_error", http.StatusInternalServerError)
		return
	}

	res := &TokenResponse{
		AccessToken:  newAccessToken.AccessToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(time.Until(newAccessToken.ExpiresAt).Seconds()),
		RefreshToken: newRefreshToken.RefreshToken,
		Scope:        strings.Join(newAccessToken.Scopes, " "),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (s *OAuth2Server) handleRefreshTokenGrant(w http.ResponseWriter, r *http.Request) {
	clientID := r.FormValue("client_id")
	clientSecret := r.FormValue("client_secret")
	refreshTokenString := r.FormValue("refresh_token")

	s.mu.RLock()
	client, ok := s.clients[clientID]
	s.mu.RUnlock()

	if !ok {
		http.Error(w, "invalid_code", http.StatusUnauthorized)
		return
	}

	if clientSecret != client.ClientSecret {
		http.Error(w, "invalid_code", http.StatusUnauthorized)
		return
	}

	accessToken, refreshToken, err := s.RefreshAccessToken(refreshTokenString)
	if err != nil {
		http.Error(w, "invalid_token", http.StatusUnauthorized)
		return
	}

	if clientID != refreshToken.ClientID {
		http.Error(w, "invalid_client", http.StatusUnauthorized)
		return
	}

	res := &TokenResponse{
		AccessToken:  accessToken.AccessToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(time.Until(accessToken.ExpiresAt).Seconds()),
		RefreshToken: refreshToken.RefreshToken,
		Scope:        strings.Join(accessToken.Scopes, " "),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// ValidateToken validates an access token
func (s *OAuth2Server) ValidateToken(token string) (*Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	accessToken, ok := s.tokens[token]
	if !ok {
		return nil, errors.New("invalid token")
	}
	if time.Now().After(accessToken.ExpiresAt) {
		return nil, errors.New("expired token")
	}

	return accessToken, nil
}

// RefreshAccessToken refreshes an access token using a refresh token
func (s *OAuth2Server) generateAccessToken(authReq *AuthorizationCode) (*Token, *RefreshToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	newAccessTokenData, err := GenerateRandomString(32)
	if err != nil {
		return nil, nil, err
	}
	newAccessToken := &Token{
		AccessToken: newAccessTokenData,
		ClientID:    authReq.ClientID,
		UserID:      authReq.UserID,
		Scopes:      authReq.Scopes,
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	}

	newRefreshTokenData, err := GenerateRandomString(32)
	if err != nil {
		return nil, nil, err
	}
	newRefreshToken := &RefreshToken{
		RefreshToken: newRefreshTokenData,
		ClientID:     authReq.ClientID,
		UserID:       authReq.UserID,
		Scopes:       authReq.Scopes,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	s.tokens[newAccessToken.AccessToken] = newAccessToken
	s.refreshTokens[newRefreshToken.RefreshToken] = newRefreshToken

	delete(s.authCodes, authReq.Code)

	return newAccessToken, newRefreshToken, nil
}

// RefreshAccessToken refreshes an access token using a refresh token
func (s *OAuth2Server) RefreshAccessToken(refreshToken string) (*Token, *RefreshToken, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existingRefreshToken, ok := s.refreshTokens[refreshToken]
	if !ok {
		return nil, nil, errors.New("token not found")
	}

	if time.Now().After(existingRefreshToken.ExpiresAt) {
		return nil, nil, errors.New("token expired")
	}

	newAccessTokenData, err := GenerateRandomString(32)
	if err != nil {
		return nil, nil, err
	}
	newAccessToken := &Token{
		AccessToken: newAccessTokenData,
		ClientID:    existingRefreshToken.ClientID,
		UserID:      existingRefreshToken.UserID,
		Scopes:      existingRefreshToken.Scopes,
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	}

	newRefreshTokenData, err := GenerateRandomString(32)
	if err != nil {
		return nil, nil, err
	}
	newRefreshToken := &RefreshToken{
		RefreshToken: newRefreshTokenData,
		ClientID:     existingRefreshToken.ClientID,
		UserID:       existingRefreshToken.UserID,
		Scopes:       existingRefreshToken.Scopes,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	s.tokens[newAccessToken.AccessToken] = newAccessToken
	s.refreshTokens[newRefreshToken.RefreshToken] = newRefreshToken

	delete(s.refreshTokens, refreshToken)

	return newAccessToken, newRefreshToken, nil
}

// RevokeToken revokes an access or refresh token
func (s *OAuth2Server) RevokeToken(token string, isRefreshToken bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !isRefreshToken {
		if _, ok := s.tokens[token]; !ok {
			return errors.New("token not found")
		}
		delete(s.tokens, token)
	} else {
		if _, ok := s.refreshTokens[token]; !ok {
			return errors.New("token not found")
		}
		delete(s.refreshTokens, token)
	}

	return nil
}

func generateCodeChallenge(verifier string) string {
	hash := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(hash[:])
}

// VerifyCodeChallenge verifies a PKCE code challenge
func VerifyCodeChallenge(codeVerifier, codeChallenge, method string) bool {
	switch method {
	case "S256":
		expected := generateCodeChallenge(codeVerifier)
		return expected == codeChallenge
	case "plain":
		return codeChallenge == codeVerifier
	default:
		return false
	}
}

// StartServer starts the OAuth2 server
func (s *OAuth2Server) StartServer(port int) error {
	// Register HTTP handlers
	http.HandleFunc("/authorize", s.HandleAuthorize)
	http.HandleFunc("/token", s.HandleToken)

	// Start the server
	fmt.Printf("Starting OAuth2 server on port %d\n", port)
	return http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
}

// Client code to demonstrate usage

// OAuth2Client represents a client application using OAuth2
type OAuth2Client struct {
	// Config is the OAuth2 configuration
	Config OAuth2Config
	// Token is the current access token
	AccessToken string
	// RefreshToken is the current refresh token
	RefreshToken string
	// TokenExpiry is when the access token expires
	TokenExpiry time.Time
}

// NewOAuth2Client creates a new OAuth2 client
func NewOAuth2Client(config OAuth2Config) *OAuth2Client {
	return &OAuth2Client{Config: config}
}

// GetAuthorizationURL returns the URL to redirect the user for authorization
func (c *OAuth2Client) GetAuthorizationURL(state string, codeChallenge string, codeChallengeMethod string) (string, error) {
	params := []string{
		"client_id=" + c.Config.ClientID,
		"redirect_url=" + c.Config.RedirectURI,
		"scope=" + strings.Join(c.Config.Scopes, " "),
		"state=" + state,
		"code_challenge=" + codeChallenge,
		"code_challenge_method=" + codeChallengeMethod,
	}
	url := c.Config.AuthorizationEndpoint + "?" + strings.Join(params, "&")

	return url, nil
}

// ExchangeCodeForToken exchanges an authorization code for tokens
func (c *OAuth2Client) ExchangeCodeForToken(code string, codeVerifier string) error {
	data := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {c.Config.ClientID},
		"client_secret": {c.Config.ClientSecret},
		"code":          {code},
		"code_verifier": {codeVerifier},
	}

	resp, err := http.PostForm(c.Config.TokenEndpoint, data)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var token TokenResponse
	err = json.NewDecoder(resp.Body).Decode(&token)
	if err != nil {
		return err
	}

	c.AccessToken = token.AccessToken
	c.RefreshToken = token.RefreshToken
	c.TokenExpiry = time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)

	return nil
}

// RefreshToken refreshes the access token using the refresh token
func (c *OAuth2Client) DoRefreshToken() error {
	data := url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {c.Config.ClientID},
		"client_secret": {c.Config.ClientSecret},
		"refresh_token": {c.RefreshToken},
	}

	resp, err := http.PostForm(c.Config.TokenEndpoint, data)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var token TokenResponse
	err = json.NewDecoder(resp.Body).Decode(&token)
	if err != nil {
		return err
	}

	c.AccessToken = token.AccessToken
	c.RefreshToken = token.RefreshToken
	c.TokenExpiry = time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)

	return nil
}

// MakeAuthenticatedRequest makes a request with the access token
func (c *OAuth2Client) MakeAuthenticatedRequest(url string, method string) (*http.Response, error) {
	client := &http.Client{}

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.AccessToken))

	resp, err := client.Do(req)

	return resp, err
}

func main() {
	// Example of starting the OAuth2 server
	server := NewOAuth2Server()

	// Register a client
	client := &OAuth2ClientInfo{
		ClientID:      "example-client",
		ClientSecret:  "example-secret",
		RedirectURIs:  []string{"http://localhost:8080/callback"},
		AllowedScopes: []string{"read", "write"},
	}
	server.RegisterClient(client)

	// Start the server in a goroutine
	go func() {
		err := server.StartServer(9000)
		if err != nil {
			fmt.Printf("Error starting server: %v\n", err)
		}
	}()

	fmt.Println("OAuth2 server is running on port 9000")

	// Example of using the client (this wouldn't actually work in main, just for demonstration)
	/*
		client := NewOAuth2Client(OAuth2Config{
			AuthorizationEndpoint: "http://localhost:9000/authorize",
			TokenEndpoint:         "http://localhost:9000/token",
			ClientID:              "example-client",
			ClientSecret:          "example-secret",
			RedirectURI:           "http://localhost:8080/callback",
			Scopes:                []string{"read", "write"},
		})

		// Generate a code verifier and challenge for PKCE
		codeVerifier, _ := GenerateRandomString(64)
		codeChallenge := GenerateCodeChallenge(codeVerifier, "S256")

		// Get the authorization URL and redirect the user
		authURL, _ := client.GetAuthorizationURL("random-state", codeChallenge, "S256")
		fmt.Printf("Please visit: %s\n", authURL)

		// After authorization, exchange the code for tokens
		client.ExchangeCodeForToken("returned-code", codeVerifier)

		// Make an authenticated request
		resp, _ := client.MakeAuthenticatedRequest("http://api.example.com/resource", "GET")
		fmt.Printf("Response: %v\n", resp)
	*/
}
