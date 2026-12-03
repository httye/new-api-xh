package controller

import (
	"net/http"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

// GetInvitationRewards 返回达标状态与发放记录。
// 查询参数：p、page_size、keyword、filter（all/eligible/granted）。
func GetInvitationRewards(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	keyword := c.Query("keyword")
	filter := strings.TrimSpace(c.Query("filter"))
	users, total, err := model.QueryUsersForInvitationReward(keyword, filter, pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}

	rules := service.InvitationRewardRulesSnapshot()
	since := time.Now().AddDate(0, 0, -rules.ActiveWindowDays).Format("2006-01-02")
	now := time.Now()
	items := make([]model.InvitationRewardOverview, 0, len(users))
	for _, user := range users {
		overview, err := model.BuildInvitationRewardOverview(user, since, now)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		overview.Eligible, overview.Missing, overview.MissingConditions = service.JudgeInvitationRewardForAdmin(overview, rules)
		if filter == "eligible" && !overview.Eligible {
			continue
		}
		items = append(items, overview)
	}

	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(items)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"page":      pageInfo.GetPage(),
			"page_size": pageInfo.GetPageSize(),
			"total":     total,
			"items":     items,
			"rules":     rules,
		},
	})
}

// CheckInvitationRewards 批量检查并发放邀请码。
// 请求体：[1,2,3] 或 {"user_ids":[1,2,3]}；不传 user_ids 时检查全部用户（最多 500 个）。
func CheckInvitationRewards(c *gin.Context) {
	var payload struct {
		UserIds []int `json:"user_ids"`
	}
	userIds := make([]int, 0)
	if err := common.DecodeJson(c.Request.Body, &payload); err == nil {
		userIds = payload.UserIds
	}
	if len(userIds) == 0 {
		ids, err := model.ListUserIdsWithoutRewardCode(invitationRewardScanLimit)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		userIds = ids
	}
	if len(userIds) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "",
			"data":    gin.H{"granted": []any{}, "checked": 0},
		})
		return
	}

	granted, err := service.GrantInvitationRewardsForUsers(userIds)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAudit(c, "invitation_reward.check", map[string]any{
		"checked": len(userIds),
		"granted": len(granted),
	})
	codes := make([]gin.H, 0, len(granted))
	for _, status := range granted {
		codes = append(codes, gin.H{
			"user_id":  status.UserId,
			"username": status.Username,
			"code":     status.RewardCode,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"checked": len(userIds),
			"granted": codes,
		},
	})
}

// invitationRewardScanLimit 是「一键检查全部」单次最多扫描的用户数。
const invitationRewardScanLimit = 500

// GetInvitationRewardSelf 返回当前登录用户自己的达标状态（用户中心展示用）。
func GetInvitationRewardSelf(c *gin.Context) {
	userId := c.GetInt("id")
	if userId <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	status, err := service.EvaluateInvitationReward(userId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, status)
}

// ClaimInvitationReward 当前用户领取/申请一枚达标邀请码。
// 审批模式下生成待审申请单，自动模式下直接发码。
func ClaimInvitationReward(c *gin.Context) {
	userId := c.GetInt("id")
	if userId <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var payload struct {
		Reason string `json:"reason"`
	}
	_ = common.DecodeJson(c.Request.Body, &payload)
	status, request, granted, err := service.SubmitInvitationRequest(userId, payload.Reason)
	if err != nil {
		switch {
		case err.Error() == model.ErrInvitationRequestPending.Error():
			common.ApiErrorT(c, "You already have an invitation request awaiting review")
		case !status.Rules.Enabled:
			common.ApiErrorT(c, "Automatic invitation code rewards are not enabled by administrator")
		default:
			if status.ClaimBlockReason != "" {
				common.ApiErrorT(c, "You cannot claim an invitation code right now: {{reason}}", map[string]any{"reason": status.ClaimBlockReason})
				return
			}
			common.ApiErrorT(c, "You have not met the invitation code requirements yet: {{reason}}", map[string]any{"reason": status.Missing})
		}
		return
	}
	if request != nil && !granted {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "",
			"data":    status,
			"note":    "request_pending_review",
		})
		return
	}
	common.ApiSuccess(c, status)
}

// ListInvitationRequests 管理员查看申请单。
func ListInvitationRequests(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	rows, total, err := model.ListInvitationRequestsForAdmin(c.Query("keyword"), c.Query("status"), pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pending, _ := model.CountPendingInvitationRequests()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"page":      pageInfo.GetPage(),
			"page_size": pageInfo.GetPageSize(),
			"total":     total,
			"pending":   pending,
			"items":     rows,
		},
	})
}

// ReviewInvitationRequest 管理员审批：通过则发码，拒绝需填原因。
func ReviewInvitationRequest(c *gin.Context) {
	var payload struct {
		Id      int    `json:"id"`
		Approve bool   `json:"approve"`
		Note    string `json:"note"`
	}
	if err := common.DecodeJson(c.Request.Body, &payload); err != nil || payload.Id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	request, code, err := service.ReviewInvitationRequest(payload.Id, c.GetInt("id"), payload.Approve, payload.Note)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	action := "invitation_request.reject"
	if payload.Approve {
		action = "invitation_request.approve"
	}
	recordManageAudit(c, action, map[string]any{
		"request_id": request.Id,
		"user_id":    request.UserId,
		"note":       payload.Note,
	})
	data := gin.H{"request": request}
	if code != nil {
		data["code"] = code.Code
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "", "data": data})
}
