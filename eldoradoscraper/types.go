package eldoradoscraper

import (
	"net/http"
	"regexp"
	"time"
)

var (
	formKeyRegex = regexp.MustCompile(`name="form_key".*?value="([^"]+)"`)
)

// Session represents an authenticated session to eldorado.net
type EldoradoSession struct {
	client   *http.Client
	baseURL  string
	isLogged bool
	lastUsed time.Time
}
