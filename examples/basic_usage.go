package main

import (
	"fmt"
	"log"
	"time"

	"github.com/nutthapong-nt/mai-chat-client.git/client"
)

func main() {
	// สร้าง client
	cli := client.NewClient(client.ClientConfig{
		AccessToken: "____________________________________.______________________________________________________________________________________________________________________________________.___________________________________________",
		MAIToken:    "mai_pat____________________________________________",
	})

	// วิธีที่ 1: ใช้ Chat (ส่งและรับในครั้งเดียว)
	response, err := cli.Chat("สวัสดีครับ", time.Second)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Response: %s\n", response)

	// วิธีที่ 2: แยกขั้นตอน
	// ตรวจสอบ token
	if !cli.IsTokenValid() {
		fmt.Println("Token expired, refreshing...")
		if err := cli.RefreshToken(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Token refreshed!")
	}

	// ส่งข้อความ
	conversationID, err := cli.SendMessage("ช่วยเขียนโค้ด Python ให้หน่อย")
	if err != nil {
		log.Fatal(err)
	}

	// ดึงคำตอบ
	message, err := cli.GetLastMessage(conversationID, time.Second)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Conversation ID: %s\n", conversationID)
	fmt.Printf("Message: %s\n", message)
}
