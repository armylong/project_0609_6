package backup

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cron-scheduler_zzl/internal/store"
)

type BackupManager struct {
	store      *store.Store
	backupDir  string
}

func NewBackupManager(s *store.Store, backupDir string) *BackupManager {
	return &BackupManager{
		store:     s,
		backupDir: backupDir,
	}
}

func (m *BackupManager) CreateBackup() (string, error) {
	if err := os.MkdirAll(m.backupDir, 0755); err != nil {
		return "", fmt.Errorf("创建备份目录失败: %w", err)
	}

	dbPath := m.store.DBPath()
	if dbPath == "" {
		dbPath = "data/scheduler.db"
	}

	src, err := os.Open(dbPath)
	if err != nil {
		return "", fmt.Errorf("打开数据库文件失败: %w", err)
	}
	defer src.Close()

	timestamp := time.Now().Format("20060102_150405")
	backupName := fmt.Sprintf("backup_%s.db", timestamp)
	backupPath := filepath.Join(m.backupDir, backupName)

	dst, err := os.Create(backupPath)
	if err != nil {
		return "", fmt.Errorf("创建备份文件失败: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(backupPath)
		return "", fmt.Errorf("复制数据失败: %w", err)
	}

	return backupPath, nil
}

func (m *BackupManager) ListBackups() ([]map[string]interface{}, error) {
	entries, err := os.ReadDir(m.backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []map[string]interface{}{}, nil
		}
		return nil, fmt.Errorf("读取备份目录失败: %w", err)
	}

	var backups []map[string]interface{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".db") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		backups = append(backups, map[string]interface{}{
			"name":     entry.Name(),
			"size":     info.Size(),
			"modified": info.ModTime().Format("2006-01-02 15:04:05"),
		})
	}

	sort.Slice(backups, func(i, j int) bool {
		mi, _ := backups[i]["modified"].(string)
		mj, _ := backups[j]["modified"].(string)
		return mi > mj
	})

	return backups, nil
}

func (m *BackupManager) RestoreBackup(backupPath string) error {
	if _, err := os.Stat(backupPath); err != nil {
		return fmt.Errorf("备份文件不存在: %w", err)
	}

	dbPath := m.store.DBPath()
	if dbPath == "" {
		dbPath = "data/scheduler.db"
	}

	src, err := os.Open(backupPath)
	if err != nil {
		return fmt.Errorf("打开备份文件失败: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(dbPath)
	if err != nil {
		return fmt.Errorf("打开目标数据库失败: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("恢复数据失败: %w", err)
	}

	return nil
}

func (m *BackupManager) DeleteBackup(name string) error {
	path := filepath.Join(m.backupDir, name)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("备份文件不存在: %w", err)
	}
	return os.Remove(path)
}

func (m *BackupManager) CleanOldBackups(keepCount int) (int, error) {
	backups, err := m.ListBackups()
	if err != nil {
		return 0, err
	}

	if len(backups) <= keepCount {
		return 0, nil
	}

	deleted := 0
	for i := keepCount; i < len(backups); i++ {
		name, _ := backups[i]["name"].(string)
		if err := m.DeleteBackup(name); err != nil {
			continue
		}
		deleted++
	}

	return deleted, nil
}
