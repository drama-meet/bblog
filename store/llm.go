package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type LLMMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LLMClient struct {
	baseURL string
	model   string
	apiKey  string
	Client  *http.Client
}

func NewLLMClient(baseURL, model, apiKey string, timeout time.Duration) *LLMClient {
	return &LLMClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		apiKey:  apiKey,
		Client:  &http.Client{Timeout: timeout},
	}
}

func (l *LLMClient) Ask(question string) (string, error) {
	return l.Chat([]LLMMessage{{Role: "user", Content: question}})
}

func (l *LLMClient) Chat(messages []LLMMessage) (string, error) {
	if l == nil {
		return "", fmt.Errorf("大模型客户端未配置")
	}
	if len(messages) == 0 {
		return "", fmt.Errorf("至少需要一条消息")
	}

	chatMessages := make([]chatMessage, 0, len(messages))
	for _, message := range messages {
		role := strings.TrimSpace(message.Role)
		content := strings.TrimSpace(message.Content)
		if role == "" || content == "" {
			return "", fmt.Errorf("消息角色和内容不能为空")
		}
		chatMessages = append(chatMessages, chatMessage{Role: role, Content: content})
	}

	body, err := json.Marshal(chatRequest{Model: l.model, Messages: chatMessages})
	if err != nil {
		return "", fmt.Errorf("构造请求体失败：%w", err)
	}

	url := l.baseURL
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("构造大模型请求失败：%w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+l.apiKey)

	resp, err := l.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求大模型失败：%w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取大模型响应失败：%w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("大模型返回非成功状态码：%s：%s", resp.Status, strings.TrimSpace(string(respBytes)))
	}

	var out chatResponse
	if err := json.Unmarshal(respBytes, &out); err != nil {
		return "", fmt.Errorf("解析大模型响应失败：%w", err)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("大模型响应中没有可用的回答")
	}
	return out.Choices[0].Message.Content, nil
}
