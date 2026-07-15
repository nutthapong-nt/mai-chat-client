package client

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// RefreshToken รีเฟรช access token
func (c *MAIChatClient) RefreshToken() error {
	if c.AccessToken == "" {
		return fmt.Errorf("access token is empty")
	}

	url := fmt.Sprintf("%s/api/oneid/oauth/refresh-token", c.BaseURL)

	req, err := http.NewRequest("POST", url, strings.NewReader("{}"))
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{
		Name:  "access_token",
		Value: c.AccessToken,
	})

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	// ดึง access_token ใหม่จาก cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "access_token" {
			c.AccessToken = cookie.Value
			return nil
		}
	}

	return fmt.Errorf("no new access token received")
}

// IsTokenValid ตรวจสอบว่า token หมดอายุหรือไม่
func (c *MAIChatClient) IsTokenValid() bool {
	if c.AccessToken == "" {
		return false
	}

	parsedToken, err := jwt.ParseWithClaims(c.AccessToken, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(""), nil
	}, jwt.WithoutClaimsValidation())

	if err != nil {
		return false
	}

	claims, ok := parsedToken.Claims.(*TokenClaims)
	if !ok {
		return false
	}

	return time.Now().Unix() < claims.Exp
}

// EnsureValidToken ตรวจสอบและรีเฟรช token ถ้าหมดอายุ
func (c *MAIChatClient) EnsureValidToken() error {
	if !c.IsTokenValid() {
		return c.RefreshToken()
	}
	return nil
}
