package client

import (
	"net/http"
	"time"
)

// NewClient สร้าง client ใหม่
func NewClient(config ClientConfig) *MAIChatClient {
	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	return &MAIChatClient{
		BaseURL:     baseURL,
		AccessToken: config.AccessToken,
		MAIToken:    config.MAIToken,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SetAccessToken ตั้งค่า access token ใหม่
func (c *MAIChatClient) SetAccessToken(token string) {
	c.AccessToken = token
}

// SetMAIToken ตั้งค่า mai token ใหม่
func (c *MAIChatClient) SetMAIToken(token string) {
	c.MAIToken = token
}
