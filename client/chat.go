package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// SendMessage ส่งข้อความใหม่และสร้าง conversation
func (c *MAIChatClient) SendMessage(content string) (string, error) {
	if c.MAIToken == "" {
		return "", fmt.Errorf("mai token is empty")
	}

	url := fmt.Sprintf("%s/api/public/openai/v1/chat/completions", c.BaseURL)

	requestBody := ChatRequest{
		Model: DefaultModel,
		Messages: []Message{
			{
				Role:    "user",
				Content: content,
			},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("error marshaling JSON: %w", err)
	}

	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.MAIToken)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response: %w", err)
	}

	var result ChatResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("error unmarshaling ChatResponse: %w", err)
	}

	return result.Data.ConversationID, nil
}

// GetLastMessage ดึงข้อความล่าสุดจาก conversation
func (c *MAIChatClient) GetLastMessage(conversationID string, pollInterval time.Duration) (string, error) {
	if err := c.EnsureValidToken(); err != nil {
		return "", fmt.Errorf("token validation failed: %w", err)
	}

	url := fmt.Sprintf("%s/api/public/v1/conversations/%s/messages", c.BaseURL, conversationID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("error creating request: %w", err)
	}

	req.AddCookie(&http.Cookie{
		Name:  "access_token",
		Value: c.AccessToken,
	})

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response: %w", err)
	}

	var result ConversationResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("error unmarshaling ConversationResponse: %w", err)
	}

	if len(result.Data.Items) == 0 {
		return "", fmt.Errorf("no messages in conversation")
	}

	if result.Data.Items[len(result.Data.Items)-1].From == "user" {
		time.Sleep(pollInterval)
		return c.GetLastMessage(conversationID, pollInterval)
	}

	return result.Data.Items[len(result.Data.Items)-1].Content, nil
}

// Chat ส่งข้อความและรับคำตอบกลับ (convenience method)
func (c *MAIChatClient) Chat(content string, pollInterval time.Duration) (string, error) {
	conversationID, err := c.SendMessage(content)
	if err != nil {
		return "", err
	}

	return c.GetLastMessage(conversationID, pollInterval)
}
