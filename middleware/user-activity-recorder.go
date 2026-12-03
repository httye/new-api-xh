package middleware

import (
	"fmt"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

// userActivityDays 记录本进程已写入过的「用户+日期」，避免每个请求都写库。
var userActivityDays = struct {
	sync.Mutex
	seen map[string]struct{}
}{seen: make(map[string]struct{})}

func activityMark(userId int, day string) string {
	return fmt.Sprintf("%d:%s", userId, day)
}

// UserActivityRecorder 记录用户当天的活跃（用于邀请码达标奖励的天数统计），
// 并在写库后异步触发一次达标判定。仅在 /v1、/v1beta 中继路由上挂载。
func UserActivityRecorder() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 只把成功的调用计入「使用 token 的天数」，失败请求不算活跃。
		if c.Writer.Status() >= 400 {
			return
		}
		if c.GetInt("id") <= 0 {
			return
		}
		userId := c.GetInt("id")
		day := time.Now().In(time.Local).Format("2006-01-02")
		mark := activityMark(userId, day)

		userActivityDays.Lock()
		_, seen := userActivityDays.seen[mark]
		if !seen {
			userActivityDays.seen[mark] = struct{}{}
		}
		userActivityDays.Unlock()
		if seen {
			return
		}

		go func() {
			if err := service.RecordUserActivityDay(userId, day); err != nil {
				common.SysLog(common.LogText("failed to record user activity day for user %d: %v", userId, err))
				userActivityDays.Lock()
				delete(userActivityDays.seen, mark)
				userActivityDays.Unlock()
				return
			}
			// 活跃天数变化后尝试一次达标发放（内部有开关与去重保护）。
			if _, _, err := service.GrantInvitationRewardIfEligible(userId); err != nil {
				common.SysLog(common.LogText("failed to evaluate invitation reward for user %d: %v", userId, err))
			}
		}()
	}
}
