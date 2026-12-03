package middleware

import (
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
)

// userLimitConfigTTL 缓存用户自身的限流配置（RPM / 并发），避免每个中继请求
// 都去读 Redis 或数据库；管理员修改后最多 10 秒生效。
const userLimitConfigTTL = 10 * time.Second

type userLimitConfigEntry struct {
	rpmLimit         int
	concurrencyLimit int
	expiresAt        time.Time
}

var userLimitConfig = struct {
	sync.Mutex
	entries map[int]userLimitConfigEntry
}{entries: make(map[int]userLimitConfigEntry)}

// userLimitConfigOf 读取用户的限流配置，0 表示对应维度不限制。
func userLimitConfigOf(userId int) userLimitConfigEntry {
	now := time.Now()
	userLimitConfig.Lock()
	entry, ok := userLimitConfig.entries[userId]
	userLimitConfig.Unlock()
	if ok && now.Before(entry.expiresAt) {
		return entry
	}

	userCache, err := model.GetUserCache(userId)
	if err != nil {
		common.SysLog(common.LogText("failed to load user limit config for user %d: %v", userId, err))
		return userLimitConfigEntry{expiresAt: now.Add(userLimitConfigTTL)}
	}

	entry = userLimitConfigEntry{
		rpmLimit:         userCache.RpmLimit,
		concurrencyLimit: userCache.ConcurrencyLimit,
		expiresAt:        now.Add(userLimitConfigTTL),
	}
	userLimitConfig.Lock()
	userLimitConfig.entries[userId] = entry
	userLimitConfig.Unlock()
	return entry
}
