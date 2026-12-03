package middleware

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/i18n"

	"github.com/gin-gonic/gin"
)

// userConcurrencyKeyTTL 是 Redis 并发计数键的兜底过期时间：即使进程异常退出
// 没有执行释放，计数也不会永久占位。
const userConcurrencyKeyTTL = time.Hour

// userConcurrencyCounter 是进程内并发计数，无 Redis 时使用。
var userConcurrencyCounter = struct {
	sync.Mutex
	inFlight map[int]int
}{inFlight: make(map[int]int)}

func acquireUserConcurrency(userId int, limit int) bool {
	key := fmt.Sprintf("userConcurrencyLimit:%d", userId)
	if common.RedisEnabled {
		ctx := context.Background()
		count, err := common.RDB.Incr(ctx, key).Result()
		if err != nil {
			// 计数组件故障时不阻断业务，仅记录日志。
			common.SysLog(common.LogText("failed to acquire user concurrency slot for user %d: %v", userId, err))
			return true
		}
		if count > int64(limit) {
			releaseUserConcurrency(userId)
			return false
		}
		common.RDB.Expire(ctx, key, userConcurrencyKeyTTL)
		return true
	}

	userConcurrencyCounter.Lock()
	defer userConcurrencyCounter.Unlock()
	if userConcurrencyCounter.inFlight[userId] >= limit {
		return false
	}
	userConcurrencyCounter.inFlight[userId]++
	return true
}

func releaseUserConcurrency(userId int) {
	key := fmt.Sprintf("userConcurrencyLimit:%d", userId)
	if common.RedisEnabled {
		ctx := context.Background()
		count, err := common.RDB.Decr(ctx, key).Result()
		if err != nil {
			common.SysLog(common.LogText("failed to release user concurrency slot for user %d: %v", userId, err))
			return
		}
		if count <= 0 {
			common.RDB.Del(ctx, key)
		}
		return
	}

	userConcurrencyCounter.Lock()
	defer userConcurrencyCounter.Unlock()
	if userConcurrencyCounter.inFlight[userId] <= 1 {
		delete(userConcurrencyCounter.inFlight, userId)
		return
	}
	userConcurrencyCounter.inFlight[userId]--
}

// UserConcurrencyLimit 按用户维度限制同时进行中的请求数。启用后读取
// users.concurrency_limit，0 表示不限制；Redis 可用时计数在实例间共享，
// 否则退化为进程内计数。请求结束后（含流式响应）自动释放占位。
func UserConcurrencyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.UserConcurrencyLimitEnabled {
			c.Next()
			return
		}
		userId := c.GetInt("id")
		if userId <= 0 {
			c.Next()
			return
		}
		limit := userLimitConfigOf(userId).concurrencyLimit
		if limit <= 0 {
			c.Next()
			return
		}
		if !acquireUserConcurrency(userId, limit) {
			abortWithOpenAiMessage(c, http.StatusTooManyRequests, i18n.T(c, i18n.MsgUserConcurrencyLimitReached, map[string]any{"Max": limit}))
			return
		}
		defer releaseUserConcurrency(userId)
		c.Next()
	}
}
