package middleware

import (
	"context"
	"fmt"
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/common/limiter"
	"github.com/QuantumNous/new-api/i18n"

	"github.com/gin-gonic/gin"
)

// userRpmWindowSeconds 是 RPM 的统计窗口长度，RPM 即“每 60 秒的请求数”。
const userRpmWindowSeconds int64 = 60

// UserRpmLimit 按用户维度限制每分钟请求数。启用后读取 users.rpm_limit，
// 0 表示该用户不受限制；Redis 可用时使用令牌桶在实例间共享计数，
// 否则退化为进程内滑动窗口计数。
func UserRpmLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.UserRpmLimitEnabled {
			c.Next()
			return
		}
		userId := c.GetInt("id")
		if userId <= 0 {
			c.Next()
			return
		}
		rpmLimit := userLimitConfigOf(userId).rpmLimit
		if rpmLimit <= 0 {
			c.Next()
			return
		}

		key := fmt.Sprintf("userRpmLimit:%d", userId)
		allowed := true
		if common.RedisEnabled {
			ctx := context.Background()
			var err error
			allowed, err = limiter.New(ctx, common.RDB).Allow(
				ctx,
				key,
				limiter.WithCapacity(int64(rpmLimit)*userRpmWindowSeconds),
				limiter.WithRate(int64(rpmLimit)),
				limiter.WithRequested(userRpmWindowSeconds),
			)
			if err != nil {
				// 限流组件故障时不阻断正常业务，仅记录日志。
				common.SysLog(common.LogText("failed to check the user rpm limit: %v", err))
				allowed = true
			}
		} else {
			inMemoryRateLimiter.Init(common.RateLimitKeyExpirationDuration)
			allowed = inMemoryRateLimiter.Request(key, rpmLimit, userRpmWindowSeconds)
		}

		if !allowed {
			abortWithOpenAiMessage(c, http.StatusTooManyRequests, i18n.T(c, i18n.MsgUserRpmLimitReached, map[string]any{"Max": rpmLimit}))
			return
		}
		c.Next()
	}
}
