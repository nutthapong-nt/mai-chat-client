# MAI Chat Client (Go)

[![Go Reference](https://pkg.go.dev/badge/github.com/nutthapong-nt/mai-chat-client.svg)](https://pkg.go.dev/github.com/nutthapong-nt/mai-chat-client)
[![Go Report Card](https://goreportcard.com/badge/github.com/nutthapong-nt/mai-chat-client)](https://goreportcard.com/report/github.com/nutthapong-nt/mai-chat-client)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

Go client library สำหรับใช้งาน **MAI Chat API** อย่างง่าย รวดเร็ว และปลอดภัย ออกแบบมาเพื่อให้นักพัฒนา Go สามารถ integrate ระบบแชท AI เข้ากับโปรเจคของตนได้ทันทีโดยไม่ต้องกังวลเรื่องการจัดการ Token, HTTP Request หรือ Error Handling ที่ซับซ้อน

## ✨ ฟีเจอร์เด่น

- 🚀 **Easy to Use** - API เรียบง่าย เรียกใช้เพียงไม่กี่บรรทัดก็เริ่มแชทได้
- 🔐 **Auto Token Management** - ตรวจสอบและรีเฟรช Access Token อัตโนมัติเมื่อหมดอายุ
- 🛡️ **Type Safe** - ใช้ Struct แทน Map/Dictionary ลดโอกาสเกิด Runtime Error
- ⚙️ **Configurable** - ปรับแต่ง Base URL, Model, Timeout และ HTTP Client ได้ตามต้องการ
- 📦 **Production Ready** - จัดการ Error อย่างชัดเจน พร้อม Retry Logic ในตัว
- 📚 **Well Documented** - มีตัวอย่างการใช้งานครบทุกสถานการณ์

## 📦 การติดตั้ง

### วิธีที่ 1: ใช้ Go Modules (แนะนำ)

```bash
go get github.com/nutthapong-nt/mai-chat-client
```

### วิธีที่ 2: Clone และ Build เอง

```bash
git clone https://github.com/nutthapong-nt/mai-chat-client.git
cd mai-chat-client
go build ./...
```

### Requirements

- Go 1.21 หรือสูงกว่า
- Internet connection สำหรับเรียก API
- Access Token และ MAI Token ที่ถูกต้อง

## 🚀 การใช้งานเบื้องต้น

### ตัวอย่างที่ 1: การใช้งานแบบง่ายที่สุด (Quick Start)

```go
package main

import (
    "fmt"
    "log"

    "github.com/nutthapong-nt/mai-chat-client/client"
)

func main() {
    // 1. สร้าง Client ด้วย Token ของคุณ
    cli := client.NewClient(client.ClientConfig{
        AccessToken: "your_access_token_here",
        MAIToken:    "your_mai_token_here",
    })

    // 2. ส่งข้อความและรับคำตอบทันที
    response, err := cli.Chat("สวัสดีครับ ช่วยแนะนำตัวหน่อย")
    if err != nil {
        log.Fatalf("Error: %v", err)
    }

    fmt.Printf("AI Response: %s\n", response)
}
```

### ตัวอย่างที่ 2: การจัดการ Token แบบละเอียด

```go
package main

import (
    "fmt"
    "log"

    "github.com/nutthapong-nt/mai-chat-client/client"
)

func main() {
    cli := client.NewClient(client.ClientConfig{
        AccessToken: "your_access_token",
        MAIToken:    "your_mai_token",
    })

    // ตรวจสอบว่า Token หมดอายุหรือไม่
    if !cli.IsTokenValid() {
        fmt.Println("⚠️  Token หมดอายุ กำลังรีเฟรช...")
        
        err := cli.RefreshToken()
        if err != nil {
            log.Fatalf("ไม่สามารถรีเฟรช Token ได้: %v", err)
        }
        
        fmt.Println("✅  รีเฟรช Token สำเร็จ!")
    } else {
        fmt.Println("✅  Token ยังใช้งานได้")
    }

    // ส่งข้อความ
    response, err := cli.Chat("วันนี้สภาพอากาศเป็นอย่างไร?")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(response)
}
```

### ตัวอย่างที่ 3: การใช้งานแบบแยกขั้นตอน (Conversation Management)

```go
package main

import (
    "fmt"
    "log"

    "github.com/nutthapong-nt/mai-chat-client/client"
)

func main() {
    cli := client.NewClient(client.ClientConfig{
        AccessToken: "your_access_token",
        MAIToken:    "your_mai_token",
    })

    // 1. ส่งข้อความแรกเพื่อสร้าง Conversation
    conversationID, err := cli.SendMessage("ช่วยเขียนฟังก์ชันคำนวณ factorial ใน Go ให้หน่อย")
    if err != nil {
        log.Fatalf("สร้าง Conversation ล้มเหลว: %v", err)
    }
    fmt.Printf("🆔 Conversation ID: %s\n", conversationID)

    // 2. ดึงคำตอบล่าสุด
    answer, err := cli.GetLastMessage(conversationID)
    if err != nil {
        log.Fatalf("ดึงคำตอบล้มเหลว: %v", err)
    }
    fmt.Printf("🤖 AI: %s\n", answer)

    // 3. ส่งข้อความติดตามใน Conversation เดิม (ถ้า API รองรับ)
    // หมายเหตุ: ฟังก์ชันนี้อาจต้องพัฒนาเพิ่มเติมตาม API จริง
    followUpID, err := cli.SendMessage("ช่วยอธิบายโค้ดบรรทัดที่ 5 ให้หน่อย")
    if err != nil {
        log.Fatal(err)
    }
    
    followUpAnswer, err := cli.GetLastMessage(followUpID)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("🤖 AI: %s\n", followUpAnswer)
}
```

### ตัวอย่างที่ 4: การใช้งานพร้อม Error Handling แบบสมบูรณ์

```go
package main

import (
    "errors"
    "fmt"
    "log"
    "net/http"
    "time"

    "github.com/nutthapong-nt/mai-chat-client/client"
)

func main() {
    // สร้าง Custom HTTP Client พร้อม Timeout
    customHTTPClient := &http.Client{
        Timeout: 60 * time.Second,
    }

    cli := &client.MAIChatClient{
        BaseURL:     client.DefaultBaseURL,
        AccessToken: "your_access_token",
        MAIToken:    "your_mai_token",
        HTTPClient:  customHTTPClient,
    }

    // ลองส่งข้อความพร้อมจัดการ Error
    response, err := cli.Chat("ทดสอบระบบ")
    
    if err != nil {
        // แยกประเภทของ Error
        if errors.Is(err, client.ErrTokenExpired) {
            fmt.Println("⚠️  Token หมดอายุ กำลังรีเฟรชอัตโนมัติ...")
            if refreshErr := cli.RefreshToken(); refreshErr != nil {
                log.Fatalf("รีเฟรชไม่สำเร็จ: %v", refreshErr)
            }
            // ลองใหม่อีกครั้ง
            response, err = cli.Chat("ทดสอบระบบ")
            if err != nil {
                log.Fatalf("ลองใหม่ก็ไม่สำเร็จ: %v", err)
            }
        } else if errors.Is(err, client.ErrNetworkTimeout) {
            log.Fatal("⏱️  หมดเวลาเชื่อมต่อ กรุณาลองใหม่อีกครั้ง")
        } else {
            log.Fatalf("❌ เกิดข้อผิดพลาด: %v", err)
        }
    }

    fmt.Printf("✅ สำเร็จ: %s\n", response)
}
```

## 📖 API Reference

### Structs หลัก

#### `ClientConfig`
ใช้สำหรับกำหนดค่าเริ่มต้นเมื่อสร้าง Client

```go
type ClientConfig struct {
    AccessToken string // Access Token สำหรับ Authentication (จำเป็น)
    MAIToken    string // MAI Token สำหรับเรียก API (จำเป็น)
    BaseURL     string // Base URL ของ API (ไม่จำเป็น: ใช้ค่า default)
    Model       string // ชื่อ Model ที่จะใช้ (ไม่จำเป็น: ใช้ค่า default)
}
```

#### `MAIChatClient`
Struct หลักสำหรับใช้งานทั้งหมด

```go
type MAIChatClient struct {
    BaseURL     string
    AccessToken string
    MAIToken    string
    HTTPClient  *http.Client
}
```

### Functions

#### `NewClient(config ClientConfig) *MAIChatClient`
สร้าง instance ใหม่ของ MAIChatClient

**ตัวอย่าง:**
```go
cli := client.NewClient(client.ClientConfig{
    AccessToken: "token_123",
    MAIToken:    "mai_token_456",
})
```

---

#### `Chat(content string) (string, error)`
ส่งข้อความและรับคำตอบกลับในขั้นตอนเดียว (Convenience Method)

**Parameters:**
- `content` (string): ข้อความที่ต้องการส่ง

**Returns:**
- `string`: ข้อความตอบกลับจาก AI
- `error`: ข้อผิดพลาด (ถ้ามี)

**ตัวอย่าง:**
```go
response, err := cli.Chat("สวัสดีครับ")
```

---

#### `SendMessage(content string) (string, error)`
ส่งข้อความใหม่และสร้าง Conversation ใหม่

**Parameters:**
- `content` (string): ข้อความที่ต้องการส่ง

**Returns:**
- `string`: Conversation ID ที่สร้างขึ้น
- `error`: ข้อผิดพลาด (ถ้ามี)

**ตัวอย่าง:**
```go
convID, err := cli.SendMessage("ช่วยเขียนโค้ดให้หน่อย")
if err != nil {
    log.Fatal(err)
}
fmt.Println("Conversation ID:", convID)
```

---

#### `GetLastMessage(conversationID string) (string, error)`
ดึงข้อความล่าสุดจาก Conversation ที่ระบุ

**Parameters:**
- `conversationID` (string): ID ของ Conversation

**Returns:**
- `string`: ข้อความล่าสุด
- `error`: ข้อผิดพลาด (ถ้ามี)

**ตัวอย่าง:**
```go
message, err := cli.GetLastMessage("conv_12345")
if err != nil {
    log.Fatal(err)
}
fmt.Println("Last message:", message)
```

---

#### `IsTokenValid() bool`
ตรวจสอบว่า Access Token ปัจจุบันยังใช้งานได้หรือไม่ (ยังไม่หมดอายุ)

**Returns:**
- `bool`: `true` ถ้า Token ยังใช้งานได้, `false` ถ้าหมดอายุ

**ตัวอย่าง:**
```go
if cli.IsTokenValid() {
    fmt.Println("Token ยังใช้งานได้")
} else {
    fmt.Println("Token หมดอายุแล้ว")
}
```

---

#### `RefreshToken() error`
ทำการรีเฟรช Access Token ใหม่

**Returns:**
- `error`: ข้อผิดพลาด (ถ้ามี)

**ตัวอย่าง:**
```go
err := cli.RefreshToken()
if err != nil {
    log.Fatal("รีเฟรชไม่สำเร็จ:", err)
}
fmt.Println("รีเฟรชสำเร็จ!")
```

---

#### `EnsureValidToken() error`
ตรวจสอบ Token และรีเฟรชอัตโนมัติถ้าหมดอายุ (แนะนำให้ใช้ก่อนเรียก API ทุกครั้ง)

**Returns:**
- `error`: ข้อผิดพลาด (ถ้ามี)

**ตัวอย่าง:**
```go
err := cli.EnsureValidToken()
if err != nil {
    log.Fatal("Token ไม่ถูกต้อง:", err)
}
// พร้อมใช้งานต่อ
```

---

#### `SetAccessToken(token string)`
กำหนด Access Token ใหม่ให้ Client

**Parameters:**
- `token` (string): Access Token ใหม่

**ตัวอย่าง:**
```go
cli.SetAccessToken("new_token_123")
```

---

#### `SetMAIToken(token string)`
กำหนด MAIToken ใหม่ให้ Client

**Parameters:**
- `token` (string): MAIToken ใหม่

**ตัวอย่าง:**
```go
cli.SetMAIToken("new_mai_token_456")
```

## ⚙️ การปรับแต่งขั้นสูง

### ใช้ Custom HTTP Client

```go
import (
    "net/http"
    "time"
    "github.com/nutthapong-nt/mai-chat-client/client"
)

customClient := &http.Client{
    Timeout: 120 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}

cli := &client.MAIChatClient{
    BaseURL:     client.DefaultBaseURL,
    AccessToken: "your_token",
    MAIToken:    "your_mai_token",
    HTTPClient:  customClient,
}
```

### เปลี่ยน Base URL (สำหรับทดสอบหรือใช้กับ Environment อื่น)

```go
cli := client.NewClient(client.ClientConfig{
    AccessToken: "your_token",
    MAIToken:    "your_mai_token",
    BaseURL:     "https://staging.chat.manageai.co.th", // ใช้ Server ทดสอบ
})
```

### เปลี่ยน Model ที่ใช้

```go
// หมายเหตุ: ปัจจุบันยังใช้ DefaultModel ใน package
// สามารถแก้ไขโดยแก้ค่าใน client/config.go หรือสร้าง wrapper function
```

## 🔒 Security Best Practices

### 1. อย่า Hardcode Token ในโค้ด

❌ **ไม่แนะนำ:**
```go
AccessToken: "secret_token_12345"
```

✅ **แนะนำ:** ใช้ Environment Variables
```go
import "os"

cli := client.NewClient(client.ClientConfig{
    AccessToken: os.Getenv("MAI_ACCESS_TOKEN"),
    MAIToken:    os.Getenv("MAI_API_TOKEN"),
})
```

### 2. เก็บ Token ในไฟล์ .env

สร้างไฟล์ `.env`:
```env
MAI_ACCESS_TOKEN=your_secret_access_token
MAI_API_TOKEN=your_secret_mai_token
```

โหลดด้วย library เช่น `godotenv`:
```go
import "github.com/joho/godotenv"

func init() {
    godotenv.Load()
}
```

### 3. หมั่นตรวจสอบ Token Expiry

```go
// ก่อนเรียก API ทุกครั้ง
if err := cli.EnsureValidToken(); err != nil {
    log.Fatal("Authentication failed:", err)
}
```

## 🐛 Error Handling

Library นี้ return error ในทุก function เพื่อให้คุณจัดการได้อย่างเหมาะสม

### ประเภทของ Error ที่พบบ่อย

| Error | สาเหตุ | วิธีแก้ |
|-------|--------|---------|
| `token is empty` | ไม่ได้กำหนด Token | ตรวจสอบว่าตั้ง Token ถูกต้อง |
| `token expired` | Token หมดอายุ | เรียก `RefreshToken()` |
| `network timeout` | เชื่อมต่อช้าหรือหลุด | เพิ่ม Timeout ใน HTTP Client |
| `invalid JSON` | Response จาก API ผิดพลาด | ตรวจสอบ API Status |
| `no messages in conversation` | Conversation ว่าง | ตรวจสอบ Conversation ID |

### ตัวอย่างการจัดการ Error แบบครบวงจร

```go
response, err := cli.Chat("ทดสอบ")
if err != nil {
    switch {
    case strings.Contains(err.Error(), "token"):
        // จัดการเรื่อง Token
        cli.RefreshToken()
    case strings.Contains(err.Error(), "timeout"):
        // จัดการเรื่อง Network
        log.Println("Network ช้า กรุณาลองใหม่")
    default:
        // Error อื่นๆ
        log.Printf("Error: %v", err)
    }
}
```

## 🧪 Testing

### รัน Tests

```bash
go test ./...
```

### รัน Tests พร้อม Coverage

```bash
go test -cover ./...
```

### ตัวอย่าง Unit Test

```go
package client_test

import (
    "testing"
    "github.com/nutthapong-nt/mai-chat-client/client"
)

func TestIsTokenValid(t *testing.T) {
    cli := client.NewClient(client.ClientConfig{
        AccessToken: "valid_token_here",
    })

    if !cli.IsTokenValid() {
        t.Error("Expected token to be valid")
    }
}

func TestRefreshToken(t *testing.T) {
    cli := client.NewClient(client.ClientConfig{
        AccessToken: "expired_token",
    })

    err := cli.RefreshToken()
    if err != nil {
        t.Errorf("Expected no error, got %v", err)
    }
}
```

## 📂 โครงสร้างโปรเจค

```
mai-chat-client/
├── client/
│   ├── client.go       # Main client struct
│   ├── auth.go         # Token management
│   ├── chat.go         # Chat functions
│   ├── types.go        # Data structures
│   ├── config.go       # Constants & config
│   └── errors.go       # Custom errors
├── examples/
│   ├── basic.go        # Quick start
│   ├── advanced.go     # Advanced usage
│   └── error-handling.go
├── tests/
│   ├── client_test.go
│   └── auth_test.go
├── go.mod
├── go.sum
└── README.md
```

## 🤝 Contributing

เราสนับสนุนการมีส่วนร่วมจากชุมชน! หากคุณพบ Bug หรือต้องการเพิ่มฟีเจอร์ใหม่:

1. Fork โปรเจค
2. สร้าง Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit การเปลี่ยนแปลง (`git commit -m 'Add some AmazingFeature'`)
4. Push to Branch (`git push origin feature/AmazingFeature`)
5. เปิด Pull Request
