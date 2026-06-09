package group

import (
	"fmt"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type GroupManager struct {
	store *store.Store
}

func NewGroupManager(s *store.Store) *GroupManager {
	return &GroupManager{store: s}
}

func (m *GroupManager) Create(name, description, color string, sortOrder int) (*model.TaskGroupInfo, error) {
	if name == "" {
		return nil, fmt.Errorf("分组名称不能为空")
	}

	existing, _ := m.store.FindGroupByName(name)
	if existing != nil {
		return nil, fmt.Errorf("分组 %s 已存在", name)
	}

	group := &model.TaskGroupInfo{
		Name:        name,
		Description: description,
		Color:       color,
		SortOrder:   sortOrder,
	}

	if group.Color == "" {
		group.Color = "#3498db"
	}

	id, err := m.store.SaveGroup(group)
	if err != nil {
		return nil, err
	}
	group.ID = id

	return group, nil
}

func (m *GroupManager) Update(name, description, color string, sortOrder int) error {
	group, err := m.store.FindGroupByName(name)
	if err != nil || group == nil {
		return fmt.Errorf("分组 %s 不存在", name)
	}

	if description != "" {
		group.Description = description
	}
	if color != "" {
		group.Color = color
	}
	group.SortOrder = sortOrder

	_, err = m.store.SaveGroup(group)
	return err
}

func (m *GroupManager) Delete(name string) error {
	tasks, err := m.store.FindTasksByGroup(name)
	if err != nil {
		return err
	}
	if len(tasks) > 0 {
		return fmt.Errorf("分组 %s 下还有 %d 个任务，请先移动或删除任务", name, len(tasks))
	}

	return m.store.DeleteGroup(name)
}

func (m *GroupManager) List() ([]*model.TaskGroupInfo, error) {
	return m.store.FindAllGroups()
}

func (m *GroupManager) Get(name string) (*model.TaskGroupInfo, error) {
	return m.store.FindGroupByName(name)
}

func (m *GroupManager) GetTaskCount(name string) (int, error) {
	tasks, err := m.store.FindTasksByGroup(name)
	if err != nil {
		return 0, err
	}
	return len(tasks), nil
}

func (m *GroupManager) MoveTasksToGroup(taskIDs []int64, groupName string) error {
	for _, id := range taskIDs {
		task, err := m.store.FindTaskByID(id)
		if err != nil || task == nil {
			continue
		}
		task.Group = groupName
		m.store.UpdateTask(task)
	}
	return nil
}
