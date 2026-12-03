package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"blog/store"

	"github.com/gin-gonic/gin"
)

type LLMHandler struct {
	llm *store.LLMClient
}

func NewLLMHandler(llm *store.LLMClient) *LLMHandler {
	return &LLMHandler{llm: llm}
}

func (h *LLMHandler) Ask(c *gin.Context) {
	question := strings.TrimSpace(c.Query("q"))
	h.askQuestion(c, question)
}

type llmChatRequest struct {
	Message  string             `json:"message"`
	Messages []store.LLMMessage `json:"messages"`
}

func (h *LLMHandler) Chat(c *gin.Context) {
	var req llmChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
		return
	}

	message := strings.TrimSpace(req.Message)
	if message != "" {
		req.Messages = append(req.Messages, store.LLMMessage{Role: "user", Content: message})
	}
	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供 message 或 messages"})
		return
	}

	answer, err := h.chat(c, req.Messages)
	if err != nil {
		return
	}
	c.JSON(http.StatusOK, gin.H{"answer": answer})
}

func (h *LLMHandler) askQuestion(c *gin.Context, question string) {
	if question == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供要询问的问题"})
		return
	}
	answer, err := h.chat(c, []store.LLMMessage{{Role: "user", Content: question}})
	if err != nil {
		return
	}
	c.JSON(http.StatusOK, gin.H{"question": question, "answer": answer})
}

func (h *LLMHandler) chat(c *gin.Context, messages []store.LLMMessage) (string, error) {
	if h.llm == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "未配置 AI_API_KEY，该服务暂不可用"})
		return "", errors.New("llm client unavailable")
	}
	answer, err := h.llm.Chat(messages)
	if err != nil {
		log.Printf("AI 服务调用失败：%v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "AI 服务调用失败"})
		return "", err
	}
	return answer, nil
}
