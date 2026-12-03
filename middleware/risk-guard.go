package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
)

type riskCacheEntry struct {
	restricted bool
	expiresAt  time.Time
}

var riskRestrictedCache = struct {
	sync.Mutex
	items map[int]riskCacheEntry
}{items: map[int]riskCacheEntry{}}

// RiskControlGuard 拦截处于风控状态的用户的中转调用。
// 结果按用户缓存 10 秒，避免每个请求都查库；账号仍可登录与申诉。
func RiskControlGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := c.GetInt("id")
		if userId <= 0 {
			c.Next()
			return
		}
		restricted, ok := cachedRiskRestriction(userId)
		if !ok {
			restricted = model.IsUserUnderRiskControl(userId)
			storeRiskRestriction(userId, restricted)
		}
		if restricted {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"message": "Your account is restricted by risk control. Please open the risk control board and submit an appeal.",
					"type":    "risk_control_restricted",
					"code":    "RISK_CONTROL_RESTRICTED",
				},
			})
			return
		}
		c.Next()
	}
}

func cachedRiskRestriction(userId int) (bool, bool) {
	riskRestrictedCache.Lock()
	defer riskRestrictedCache.Unlock()
	entry, ok := riskRestrictedCache.items[userId]
	if !ok || time.Now().After(entry.expiresAt) {
		return false, false
	}
	return entry.restricted, true
}

func storeRiskRestriction(userId int, restricted bool) {
	riskRestrictedCache.Lock()
	defer riskRestrictedCache.Unlock()
	riskRestrictedCache.items[userId] = riskCacheEntry{
		restricted: restricted,
		expiresAt:  time.Now().Add(5 * time.Second),
	}
}

// InvalidateRiskRestriction 在解除风控后清理缓存。
func InvalidateRiskRestriction(userId int) {
	riskRestrictedCache.Lock()
	defer riskRestrictedCache.Unlock()
	delete(riskRestrictedCache.items, userId)
	common.SysLog(common.LogText("risk restriction cache invalidated for user %d", userId))
}
