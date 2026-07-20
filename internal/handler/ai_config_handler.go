package handler

import (
	"net/http"
	"pai-smart-go/internal/config"
	"strings"

	"github.com/gin-gonic/gin"
)

// AIConfigHandler handles admin model configuration APIs.
type AIConfigHandler struct{}

// NewAIConfigHandler creates a new AIConfigHandler.
func NewAIConfigHandler() *AIConfigHandler {
	return &AIConfigHandler{}
}

// GetAIConfig returns the current runtime model configuration.
func (h *AIConfigHandler) GetAIConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "success",
		"data":    config.GetAIModelConfig(),
	})
}

// UpdateAIConfig updates the runtime model configuration and persists it.
func (h *AIConfigHandler) UpdateAIConfig(c *gin.Context) {
	var req config.AIModelConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": http.StatusBadRequest, "message": "无效的请求负载", "data": nil})
		return
	}

	req.Embedding.BaseURL = strings.TrimRight(strings.TrimSpace(req.Embedding.BaseURL), "/")
	req.Embedding.Model = strings.TrimSpace(req.Embedding.Model)
	req.LLM.BaseURL = strings.TrimRight(strings.TrimSpace(req.LLM.BaseURL), "/")
	req.LLM.Model = strings.TrimSpace(req.LLM.Model)

	if req.Embedding.BaseURL == "" || req.Embedding.Model == "" || req.Embedding.Dimensions <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": http.StatusBadRequest, "message": "Embedding base_url、model 和 dimensions 不能为空", "data": nil})
		return
	}
	if req.LLM.BaseURL == "" || req.LLM.Model == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": http.StatusBadRequest, "message": "LLM base_url 和 model 不能为空", "data": nil})
		return
	}
	if req.LLM.Generation.Temperature < 0 || req.LLM.Generation.TopP < 0 || req.LLM.Generation.MaxTokens < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": http.StatusBadRequest, "message": "生成参数不能小于 0", "data": nil})
		return
	}

	if err := config.UpdateAIModelConfig(req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": http.StatusInternalServerError, "message": "保存模型配置失败", "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "模型配置已保存并立即生效",
		"data":    config.GetAIModelConfig(),
	})
}
