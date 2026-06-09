package tag

import (
	"fmt"
	"strings"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type TagManager struct {
	store *store.Store
}

func NewTagManager(s *store.Store) *TagManager {
	return &TagManager{store: s}
}

func (m *TagManager) Create(name, color string) (*model.TaskTagInfo, error) {
	if name == "" {
		return nil, fmt.Errorf("标签名称不能为空")
	}

	if color == "" {
		color = "#95a5a6"
	}

	tag := &model.TaskTagInfo{
		Name:  name,
		Color: color,
	}

	id, err := m.store.SaveTag(tag)
	if err != nil {
		return nil, err
	}
	tag.ID = id

	return tag, nil
}

func (m *TagManager) Delete(name string) error {
	return m.store.DeleteTag(name)
}

func (m *TagManager) List() ([]*model.TaskTagInfo, error) {
	return m.store.FindAllTags()
}

func (m *TagManager) AddTagToTask(taskID int64, tagName string) error {
	task, err := m.store.FindTaskByID(taskID)
	if err != nil || task == nil {
		return fmt.Errorf("任务不存在")
	}

	tags := ParseTags(task.Tags)
	for _, t := range tags {
		if t == tagName {
			return nil
		}
	}

	tags = append(tags, tagName)
	task.Tags = JoinTags(tags)
	return m.store.UpdateTask(task)
}

func (m *TagManager) RemoveTagFromTask(taskID int64, tagName string) error {
	task, err := m.store.FindTaskByID(taskID)
	if err != nil || task == nil {
		return fmt.Errorf("任务不存在")
	}

	tags := ParseTags(task.Tags)
	var newTags []string
	for _, t := range tags {
		if t != tagName {
			newTags = append(newTags, t)
		}
	}

	task.Tags = JoinTags(newTags)
	return m.store.UpdateTask(task)
}

func (m *TagManager) FindTasksByTag(tag string) ([]*model.Task, error) {
	return m.store.FindTasksByTag(tag)
}

func (m *TagManager) GetTagStats() (map[string]int, error) {
	tags, err := m.store.FindAllTags()
	if err != nil {
		return nil, err
	}

	stats := make(map[string]int)
	for _, tag := range tags {
		tasks, err := m.store.FindTasksByTag(tag.Name)
		if err == nil {
			stats[tag.Name] = len(tasks)
		}
	}

	return stats, nil
}

func ParseTags(tagsStr string) []string {
	if tagsStr == "" {
		return nil
	}
	parts := strings.Split(tagsStr, ",")
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func JoinTags(tags []string) string {
	return strings.Join(tags, ",")
}
