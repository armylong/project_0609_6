package cmd

import (
	"fmt"
	"os"

	"cron-scheduler_zzl/internal/backup"
	"cron-scheduler_zzl/internal/store"
)

type BackupCmd struct {
	manager *backup.BackupManager
}

func NewBackupCmd(s *store.Store) *BackupCmd {
	return &BackupCmd{
		manager: backup.NewBackupManager(s, "data/backups"),
	}
}

func (c *BackupCmd) RunCreate() {
	path, err := c.manager.CreateBackup()
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建备份失败: %v\n", err)
		return
	}
	fmt.Fprintf(os.Stderr, "备份创建成功: %s\n", path)
}

func (c *BackupCmd) RunList() {
	backups, err := c.manager.ListBackups()
	if err != nil {
		fmt.Fprintf(os.Stderr, "获取备份列表失败: %v\n", err)
		return
	}

	if len(backups) == 0 {
		fmt.Fprintf(os.Stderr, "没有备份记录\n")
		return
	}

	fmt.Fprintf(os.Stderr, "\n备份列表:\n")
	fmt.Fprintf(os.Stderr, "%-30s %12s %s\n", "名称", "大小", "修改时间")
	fmt.Fprintf(os.Stderr, "%-30s %12s %s\n", "──────", "────", "──────────")

	for _, b := range backups {
		name, _ := b["name"].(string)
		size, _ := b["size"].(int64)
		modified, _ := b["modified"].(string)
		fmt.Fprintf(os.Stderr, "%-30s %10d B %s\n", name, size, modified)
	}
}

func (c *BackupCmd) RunRestore(name string) {
	path := "data/backups/" + name
	if err := c.manager.RestoreBackup(path); err != nil {
		fmt.Fprintf(os.Stderr, "恢复备份失败: %v\n", err)
		return
	}
	fmt.Fprintf(os.Stderr, "备份恢复成功: %s\n", name)
}

func (c *BackupCmd) RunDelete(name string) {
	if err := c.manager.DeleteBackup(name); err != nil {
		fmt.Fprintf(os.Stderr, "删除备份失败: %v\n", err)
		return
	}
	fmt.Fprintf(os.Stderr, "备份删除成功: %s\n", name)
}

func (c *BackupCmd) RunClean(keepCount int) {
	deleted, err := c.manager.CleanOldBackups(keepCount)
	if err != nil {
		fmt.Fprintf(os.Stderr, "清理备份失败: %v\n", err)
		return
	}
	fmt.Fprintf(os.Stderr, "清理完成, 删除了 %d 个旧备份\n", deleted)
}
