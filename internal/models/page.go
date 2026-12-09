package models

// PageData holds template data for the main layout page.
type PageData struct {
	Query   string
	Results []struct {
		Title       string
		URL         string
		Description string
	}
	Flashes []string
	User    *SessionData
}

// RegisterData holds template data for the registration page.
type RegisterData struct {
	Error    string
	Username string
	Email    string
}

// LoginData holds template data for the login page.
type LoginData struct {
	Error    string
	Username string
}
