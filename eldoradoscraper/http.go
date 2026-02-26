package eldoradoscraper

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// NewEldoradoSession creates a new independent session
func NewEldoradoSession() *EldoradoSession {
	jar, err := cookiejar.New(nil)
	if err != nil {
		log.Fatalf("cannot create cookie jar: %v", err)
	}

	client := &http.Client{
		Jar:     jar,
		Timeout: 30 * time.Second,
	}

	return &EldoradoSession{
		client:  client,
		baseURL: "https://www.eldorado.net",
	}
}

// Login authenticates the user and marks session as logged in
func (s *EldoradoSession) Login(ctx context.Context, email, password string) error {
	if email == "" || password == "" {
		return fmt.Errorf("email and password are required")
	}

	// Step 1: GET login page → extract form_key
	loginURL := s.baseURL + "/customer/account/login/"
	req, err := http.NewRequestWithContext(ctx, "GET", loginURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create login GET request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("login page GET failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("login page returned %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("cannot read login page: %w", err)
	}

	match := formKeyRegex.FindStringSubmatch(string(body))
	if len(match) < 2 {
		return fmt.Errorf("form_key not found in login page")
	}
	formKey := match[1]

	// Step 2: POST login
	postURL := s.baseURL + "/customer/account/loginPost/"

	form := url.Values{}
	form.Set("form_key", formKey)
	form.Set("login[username]", email)
	form.Set("login[password]", password)
	form.Set("persistent_remember_me", "1")
	form.Set("send", "1")

	req, err = http.NewRequestWithContext(ctx, "POST", postURL, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create login POST request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", s.baseURL)
	req.Header.Set("Referer", loginURL)

	resp, err = s.client.Do(req)
	if err != nil {
		return fmt.Errorf("login POST failed: %w", err)
	}
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("cannot read login response: %w", err)
	}
	if !strings.Contains(string(body), "Account Settings") {
		return fmt.Errorf("login failed - check credentials")
	}

	// Better success criteria (adjust according to real redirect / content)
	if resp.Request.URL.String() != loginURL && // redirected away from login
		!strings.Contains(strings.ToLower(string(body)), "invalid login") {
		s.isLogged = true
		s.lastUsed = time.Now()
		return nil
	}

	return fmt.Errorf("login failed - still on login page or error message detected")
}

// IsAuthenticated returns whether login was successful
func (s *EldoradoSession) IsAuthenticated() bool {
	return s.isLogged
}

// Client returns the underlying http.Client with cookies (for reuse)
func (s *EldoradoSession) Client() *http.Client {
	return s.client
}

// Search performs a catalog search for the given query string
// Returns the full page body (as string) or error
func (s *EldoradoSession) Search(ctx context.Context, query string) (string, error) {
	if !s.isLogged {
		return "", fmt.Errorf("not logged in  call Login first")
	}

	searchURL := s.baseURL + "/catalogsearch/result/?q=" + url.QueryEscape(query)

	req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create search request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("search returned status %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("cannot read search response: %w", err)
	}
	if strings.Contains(strings.ToLower(string(bodyBytes)), "we could not find anything for") {
		return "", fmt.Errorf("no results found for query: %s", query)
	}

	s.lastUsed = time.Now()
	return string(bodyBytes), nil
}

func ExtractImagesURLs(html string) []string {
	re := regexp.MustCompile(`"full"\s*:\s*"([^"]+)"`)
	matches := re.FindAllStringSubmatch(html, -1)

	var urls []string
	seen := make(map[string]bool)

	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		url := strings.ReplaceAll(m[1], `\/`, `/`)
		if !seen[url] {
			seen[url] = true
			urls = append(urls, url)
		}
	}
	return urls
}
