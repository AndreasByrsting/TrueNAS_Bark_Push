package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time" // 1. 导入 time 包
)

type TrueNasSlackPayload struct {
	Text string `json:"text"`
}

const (
  // 您的Bark推送地址
	BarkBaseURL = "https://api.day.app"
  // 您的Bark推动密钥
	BarkKey     = "您的Bark密钥"
  // 您的Bark消息推送标题
	BarkTitle   = "TrueNas消息推送"
  // 服务监听端口
	LessonPort  = 65005
)

// 2. 创建一个带超时的 HTTP 客户端
var barkClient = &http.Client{
	Timeout: 5 * time.Second, // 5秒超时，防止卡死
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Read body error", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var payload TrueNasSlackPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		payload.Text = string(body)
	}
	if payload.Text == "" {
		payload.Text = "收到空消息推送"
	}
	log.Printf("收到消息：%s\n", payload.Text)

	encodedTitle := url.PathEscape(BarkTitle)
	encodedText := url.PathEscape(payload.Text)
	barkURL := fmt.Sprintf("%s/%s/%s/%s", BarkBaseURL, BarkKey, encodedTitle, encodedText)

	// 3. 使用带超时的客户端
	resp, err := barkClient.Get(barkURL)
	if err != nil {
		log.Printf("推送Bark消息失败：%v\n", err)
		http.Error(w, "forward to bark failed", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// 4. 读取并丢弃响应体，避免连接泄漏
	io.Copy(io.Discard, resp.Body)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
	log.Println("成功推送消息")
}

func main() {
	http.HandleFunc("/webhook", webhookHandler)
	log.Printf("Bark转发服务已启动，正在监听端口：%d\n", LessonPort)
	if err := http.ListenAndServe("0.0.0.0:"+strconv.Itoa(LessonPort), nil); err != nil {
		log.Fatal(err)
	}
}
