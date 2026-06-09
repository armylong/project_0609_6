package cmd

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"cron-scheduler_zzl/internal/store"
	"cron-scheduler_zzl/internal/webhook"
)

type WebhookHandler struct {
	manager *webhook.WebhookManager
	store   *store.Store
}

func NewWebhookHandler(s *store.Store) *WebhookHandler {
	return &WebhookHandler{
		manager: webhook.NewWebhookManager(s),
		store:   s,
	}
}

func (h *WebhookHandler) CreateWebhook(c *gin.Context) {
	var req struct {
		Name   string `json:"name" binding:"required"`
		URL    string `json:"url" binding:"required"`
		Secret string `json:"secret"`
		Events string `json:"events"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	wh, err := h.manager.Create(req.Name, req.URL, req.Secret, req.Events)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": wh})
}

func (h *WebhookHandler) ListWebhooks(c *gin.Context) {
	webhooks, err := h.manager.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": webhooks})
}

func (h *WebhookHandler) GetWebhook(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	wh, err := h.manager.Get(id)
	if err != nil || wh == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Webhook不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": wh})
}

func (h *WebhookHandler) UpdateWebhook(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var req struct {
		Name     string `json:"name"`
		URL      string `json:"url"`
		Secret   string `json:"secret"`
		Events   string `json:"events"`
		IsActive *bool  `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	if err := h.manager.Update(id, req.Name, req.URL, req.Secret, req.Events, isActive); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

func (h *WebhookHandler) DeleteWebhook(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.manager.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func (h *WebhookHandler) TestWebhook(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.manager.Test(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "测试成功"})
}
