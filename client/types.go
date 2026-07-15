package client

import (
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

// TokenClaims สำหรับ decode JWT token
type TokenClaims struct {
	Exp int64 `json:"exp"`
	jwt.RegisteredClaims
}

// ChatRequest สำหรับส่ง request ไปยัง OpenAI API
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// Message structure
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatResponseData โครงสร้างข้อมูลภายใน data
type ChatResponseData struct {
	ChatSurface    string `json:"chat_surface"`
	ConversationID string `json:"conversation_id"`
	MessageID      string `json:"message_id"`
	RunID          string `json:"run_id"`
	RunState       string `json:"run_state"`
}

// ChatResponse โครงสร้าง Response หลักของ INET-AI
type ChatResponse struct {
	Status  bool             `json:"status"`
	Message string           `json:"message"`
	Code    int              `json:"code"`
	Data    ChatResponseData `json:"data"`
}

// ConversationResponse สำหรับรับ conversation list
type ConversationResponse struct {
	Data struct {
		Items []struct {
			Content string `json:"content"`
			From    string `json:"from"`
		} `json:"items"`
	} `json:"data"`
}

// MAIChatClient โครงสร้างหลักสำหรับใช้งาน
type MAIChatClient struct {
	BaseURL     string
	AccessToken string
	MAIToken    string
	HTTPClient  *http.Client
}
