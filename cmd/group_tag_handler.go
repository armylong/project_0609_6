package cmd

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"cron-scheduler_zzl/internal/group"
	"cron-scheduler_zzl/internal/store"
	"cron-scheduler_zzl/internal/tag"
)

type GroupTagHandler struct {
	groupManager *group.GroupManager
	tagManager   *tag.TagManager
}

func NewGroupTagHandler(s *store.Store) *GroupTagHandler {
	return &GroupTagHandler{
		groupManager: group.NewGroupManager(s),
		tagManager:   tag.NewTagManager(s),
	}
}

func (h *GroupTagHandler) CreateGroup(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		Color       string `json:"color"`
		SortOrder   int    `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	g, err := h.groupManager.Create(req.Name, req.Description, req.Color, req.SortOrder)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": g})
}

func (h *GroupTagHandler) ListGroups(c *gin.Context) {
	groups, err := h.groupManager.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": groups})
}

func (h *GroupTagHandler) DeleteGroup(c *gin.Context) {
	name := c.Param("name")
	if err := h.groupManager.Delete(name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func (h *GroupTagHandler) MoveTasksToGroup(c *gin.Context) {
	var req struct {
		TaskIDs    []int64 `json:"task_ids" binding:"required"`
		GroupName  string  `json:"group_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.groupManager.MoveTasksToGroup(req.TaskIDs, req.GroupName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "移动成功"})
}

func (h *GroupTagHandler) CreateTag(c *gin.Context) {
	var req struct {
		Name  string `json:"name" binding:"required"`
		Color string `json:"color"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	t, err := h.tagManager.Create(req.Name, req.Color)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": t})
}

func (h *GroupTagHandler) ListTags(c *gin.Context) {
	tags, err := h.tagManager.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tags})
}

func (h *GroupTagHandler) DeleteTag(c *gin.Context) {
	name := c.Param("name")
	if err := h.tagManager.Delete(name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func (h *GroupTagHandler) AddTagToTask(c *gin.Context) {
	taskID, _ := strconv.ParseInt(c.Param("task_id"), 10, 64)
	var req struct {
		Tag string `json:"tag" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.tagManager.AddTagToTask(taskID, req.Tag); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "标签添加成功"})
}

func (h *GroupTagHandler) RemoveTagFromTask(c *gin.Context) {
	taskID, _ := strconv.ParseInt(c.Param("task_id"), 10, 64)
	tagName := c.Param("tag")

	if err := h.tagManager.RemoveTagFromTask(taskID, tagName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "标签移除成功"})
}

func (h *GroupTagHandler) GetTagStats(c *gin.Context) {
	stats, err := h.tagManager.GetTagStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": stats})
}
