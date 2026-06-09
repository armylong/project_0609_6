package lock

import (
	"fmt"
	"time"

	"cron-scheduler_zzl/internal/store"
)

type DistributedLock struct {
	store   *store.Store
	holder  string
}

func NewDistributedLock(s *store.Store, holder string) *DistributedLock {
	return &DistributedLock{
		store:  s,
		holder: holder,
	}
}

func (l *DistributedLock) Acquire(resource string, ttl time.Duration) (bool, error) {
	expiresAt := time.Now().Add(ttl).Format("2006-01-02 15:04:05")
	return l.store.AcquireLock(resource, l.holder, expiresAt)
}

func (l *DistributedLock) Release(resource string) error {
	return l.store.ReleaseLock(resource, l.holder)
}

func (l *DistributedLock) IsLocked(resource string) (bool, string, error) {
	return l.store.IsLocked(resource)
}

func (l *DistributedLock) TryWithLock(resource string, ttl time.Duration, fn func() error) error {
	acquired, err := l.Acquire(resource, ttl)
	if err != nil {
		return fmt.Errorf("获取锁失败: %w", err)
	}
	if !acquired {
		return fmt.Errorf("资源 %s 已被锁定", resource)
	}

	defer l.Release(resource)

	return fn()
}
