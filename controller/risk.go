package controller

import (
	"net/http"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
)

// maskUsername 对公开大板展示的用户名做脱敏：保留首尾各 2 个字符。
func maskUsername(name string) string {
	runes := []rune(name)
	if len(runes) <= 2 {
		return string(runes[:1]) + "***"
	}
	if len(runes) <= 5 {
		return string(runes[:1]) + "***" + string(runes[len(runes)-1:])
	}
	return string(runes[:2]) + "***" + string(runes[len(runes)-2:])
}

// GetRiskBoard 风控大板：全站可见（含脱敏的处置结果）。
func GetRiskBoard(c *gin.Context) {
	now := time.Now()
	stats, err := model.GetRiskBoardStats(now)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	notices, err := model.ListRiskNotices(20)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	events, _, err := model.ListRiskEvents(0, 10)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	publicNotices := make([]gin.H, 0, len(notices))
	for _, item := range notices {
		publicNotices = append(publicNotices, gin.H{
			"id":          item.Id,
			"username":    maskUsername(item.Username),
			"reason":      item.Reason,
			"status":      item.Status,
			"created_at":  item.CreatedAt,
			"released_at": item.ReleasedAt,
		})
	}
	publicEvents := make([]gin.H, 0, len(events))
	for _, event := range events {
		publicEvents = append(publicEvents, gin.H{
			"id":         event.Id,
			"type":       event.Type,
			"count":      event.Count,
			"detail":     event.Detail,
			"created_at": event.CreatedAt,
		})
	}
	common.ApiSuccess(c, gin.H{
		"stats":   stats,
		"notices": publicNotices,
		"events":  publicEvents,
		"rules": gin.H{
			"user_per_minute": common.RiskUserPerMinuteLimit,
			"ip_per_minute":   common.RiskIpPerMinuteLimit,
			"auto_control":    common.RiskAutoControlEnabled,
			"scan_enabled":    common.RiskScanEnabled,
			"scan_interval":   common.RiskScanIntervalSeconds,
		},
	})
}

// GetMyRiskStatus 返回当前用户的风控状态与申诉进度。
func GetMyRiskStatus(c *gin.Context) {
	userId := c.GetInt("id")
	if userId <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	control, err := model.GetRiskControlForUser(userId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"control": control})
}

// SubmitRiskAppeal 用户提交解除风控申请。
func SubmitRiskAppeal(c *gin.Context) {
	userId := c.GetInt("id")
	if userId <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var payload struct {
		Reason string `json:"reason"`
	}
	_ = common.DecodeJson(c.Request.Body, &payload)
	if strings.TrimSpace(payload.Reason) == "" {
		common.ApiErrorT(c, "Please describe why the restriction should be lifted")
		return
	}
	control, err := model.SubmitRiskAppeal(userId, payload.Reason, time.Now())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, control)
}

// GetRiskEvents 管理员查看异常事件列表。
func GetRiskEvents(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	events, total, err := model.ListRiskEvents(pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "", "data": gin.H{
		"page": pageInfo.GetPage(), "page_size": pageInfo.GetPageSize(), "total": total, "items": events,
	}})
}

// GetRiskControls 管理员查看风控处置单。
func GetRiskControls(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	items, total, err := model.ListRiskControls(c.Query("status"), pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{
		"page": pageInfo.GetPage(), "page_size": pageInfo.GetPageSize(), "total": total, "items": items,
	})
}

// ControlRiskUser 管理员手动风控某个用户。
func ControlRiskUser(c *gin.Context) {
	var payload struct {
		UserId int    `json:"user_id"`
		Reason string `json:"reason"`
	}
	if err := common.DecodeJson(c.Request.Body, &payload); err != nil || payload.UserId <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if strings.TrimSpace(payload.Reason) == "" {
		common.ApiErrorT(c, "Please provide a reason for the restriction")
		return
	}
	if model.IsUserUnderRiskControl(payload.UserId) {
		common.ApiErrorT(c, "This user is already under risk control")
		return
	}
	control, err := model.CreateRiskControl(payload.UserId, model.RiskEventTypeManual, payload.Reason, "manual", c.ClientIP(), time.Now())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, control)
}

// ReleaseRiskUser 管理员解除风控。
func ReleaseRiskUser(c *gin.Context) {
	var payload struct {
		Id   int    `json:"id"`
		Note string `json:"note"`
	}
	if err := common.DecodeJson(c.Request.Body, &payload); err != nil || payload.Id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if err := model.ReleaseRiskControl(payload.Id, c.GetInt("id"), payload.Note, time.Now()); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

// ReviewRiskAppealAdmin 管理员审批申诉。
func ReviewRiskAppealAdmin(c *gin.Context) {
	var payload struct {
		Id      int    `json:"id"`
		Approve bool   `json:"approve"`
		Note    string `json:"note"`
	}
	if err := common.DecodeJson(c.Request.Body, &payload); err != nil || payload.Id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if !payload.Approve && strings.TrimSpace(payload.Note) == "" {
		common.ApiErrorT(c, "Please provide a reason for rejecting the appeal")
		return
	}
	if err := model.ReviewRiskAppeal(payload.Id, payload.Approve, payload.Note, c.GetInt("id"), time.Now()); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

// TriggerRiskScan 管理员手动触发一次巡检。
func TriggerRiskScan(c *gin.Context) {
	events, controlled, err := model.ScanAbnormalCalls(time.Now())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"events": events, "controlled": controlled})
}

// GetRiskSettings 返回风控参数（管理员）。
func GetRiskSettings(c *gin.Context) {
	common.ApiSuccess(c, gin.H{
		"scan_enabled":    common.RiskScanEnabled,
		"user_per_minute": common.RiskUserPerMinuteLimit,
		"ip_per_minute":   common.RiskIpPerMinuteLimit,
		"auto_control":    common.RiskAutoControlEnabled,
		"scan_interval":   common.RiskScanIntervalSeconds,
	})
}
