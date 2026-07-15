package client

// DefaultConfig ค่า default ต่างๆ
const (
	DefaultBaseURL = "https://chat.manageai.co.th"
	DefaultModel   = "MAI-GPT-CHAT-Thinking"
)

// ClientConfig สำหรับตั้งค่า client
type ClientConfig struct {
	AccessToken string
	MAIToken    string
	BaseURL     string // optional, ใช้ DefaultBaseURL ถ้าไม่ระบุ
	Model       string // optional, ใช้ DefaultModel ถ้าไม่ระบุ
}
