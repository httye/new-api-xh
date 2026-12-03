package model

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"

	"gorm.io/gorm"
)

const (
	RiskEventTypeUserBurst = "user_burst" // 单用户高频调用
	RiskEventTypeIPBurst   = "ip_burst"   // 同 IP 高频调用
	RiskEventTypeManual    = "manual"     // 管理员手动
	RiskEventTypeAiReview  = "ai_review"  // 巡检汇总

	RiskStatusActive         = 1 // 风控中
	RiskStatusReleased       = 2 // 已解除
	RiskStatusAppealPending  = 3 // 申诉待审
	RiskStatusAppealRejected = 4 // 申诉被拒
)

// RiskEvent 是一次异常调用事件（巡检产出）。
type RiskEvent struct {
	Id        int    `json:"id"`
	UserId    int    `json:"user_id" gorm:"index"`
	Type      string `json:"type" gorm:"type:varchar(24);index"`
	Ip        string `json:"ip" gorm:"type:varchar(64);index"`
	Detail    string `json:"detail" gorm:"type:varchar(255)"`
	Count     int    `json:"count"`
	CreatedAt int64  `json:"created_at" gorm:"bigint;index"`
}

func (RiskEvent) TableName() string { return "risk_events" }

// RiskControl 是对某个用户的风控处置单。
type RiskControl struct {
	Id           int    `json:"id"`
	UserId       int    `json:"user_id" gorm:"index"`
	Username     string `json:"username" gorm:"type:varchar(64)"`
	Source       string `json:"source" gorm:"type:varchar(16)"`
	Reason       string `json:"reason" gorm:"type:varchar(255)"`
	Status       int    `json:"status" gorm:"type:int;default:1;index"`
	Ip           string `json:"ip" gorm:"type:varchar(64)"`
	CreatedAt    int64  `json:"created_at" gorm:"bigint;index"`
	ReleasedAt   int64  `json:"released_at" gorm:"bigint"`
	HandledBy    int    `json:"handled_by"`
	AppealReason string `json:"appeal_reason" gorm:"type:varchar(255)"`
	AppealedAt   int64  `json:"appealed_at" gorm:"bigint"`
	ReviewNote   string `json:"review_note" gorm:"type:varchar(255)"`
}

func (RiskControl) TableName() string { return "risk_controls" }

// CreateRiskEvent 记录一条异常事件。
func CreateRiskEvent(userId int, eventType, ip, detail string, count int, now time.Time) error {
	return DB.Create(&RiskEvent{
		UserId:    userId,
		Type:      eventType,
		Ip:        ip,
		Detail:    detail,
		Count:     count,
		CreatedAt: now.Unix(),
	}).Error
}

// ScanAbnormalCalls 巡检最近一分钟的调用日志：
//   - 单用户调用次数超过 RiskUserPerMinuteLimit
//   - 同一 IP 调用次数超过 RiskIpPerMinuteLimit
//
// 返回新增的事件数与被自动风控的用户数。
func ScanAbnormalCalls(now time.Time) (int, int, error) {
	since := now.Add(-time.Minute).Unix()

	type agg struct {
		UserId int
		Ip     string
		Calls  int
	}
	rows := make([]agg, 0)
	if err := LOG_DB.Model(&Log{}).
		Select("user_id, ip, COUNT(*) AS calls").
		Where("created_at >= ? AND user_id > 0", since).
		Group("user_id, ip").
		Scan(&rows).Error; err != nil {
		return 0, 0, err
	}

	events := 0
	controlled := 0
	for _, row := range rows {
		if row.UserId <= 0 {
			continue
		}
		if common.RiskUserPerMinuteLimit > 0 && row.Calls > common.RiskUserPerMinuteLimit {
			detail := "user burst: " + strconv.Itoa(row.Calls) + " calls/min from ip " + row.Ip
			if err := CreateRiskEvent(row.UserId, RiskEventTypeUserBurst, row.Ip, detail, row.Calls, now); err != nil {
				return events, controlled, err
			}
			events++
			if common.RiskAutoControlEnabled && !IsUserUnderRiskControl(row.UserId) {
				if _, err := CreateRiskControl(row.UserId, RiskEventTypeUserBurst, detail, "rule", row.Ip, now); err == nil {
					controlled++
				}
			}
		}
		if common.RiskIpPerMinuteLimit > 0 && row.Calls > common.RiskIpPerMinuteLimit {
			detail := "ip burst: " + strconv.Itoa(row.Calls) + " calls/min"
			if err := CreateRiskEvent(row.UserId, RiskEventTypeIPBurst, row.Ip, detail, row.Calls, now); err != nil {
				return events, controlled, err
			}
			events++
			if common.RiskAutoControlEnabled && !IsUserUnderRiskControl(row.UserId) {
				if _, err := CreateRiskControl(row.UserId, RiskEventTypeIPBurst, detail, "rule", row.Ip, now); err == nil {
					controlled++
				}
			}
		}
	}
	return events, controlled, nil
}

// IsUserUnderRiskControl 判断用户是否正被风控。
func IsUserUnderRiskControl(userId int) bool {
	var count int64
	_ = DB.Model(&RiskControl{}).
		Where("user_id = ? AND status IN ?", userId, []int{RiskStatusActive, RiskStatusAppealPending, RiskStatusAppealRejected}).
		Count(&count).Error
	return count > 0
}

// CreateRiskControl 对用户执行风控：写处置单，账号仍可登录，
// 但所有中转调用会被 RiskControlGuard 拦截，用户可提交申诉解除。
func CreateRiskControl(userId int, eventType, reason, source, ip string, now time.Time) (*RiskControl, error) {
	user, err := GetUserById(userId, false)
	if err != nil {
		return nil, err
	}
	control := &RiskControl{
		UserId:    userId,
		Username:  user.Username,
		Source:    source,
		Reason:    truncate(reason, 255),
		Status:    RiskStatusActive,
		Ip:        ip,
		CreatedAt: now.Unix(),
	}
	if err := DB.Create(control).Error; err != nil {
		return nil, err
	}
	RecordLog(userId, LogTypeSystem, common.NewMessage("Account restricted by risk control: {{reason}}", map[string]any{"reason": control.Reason}))
	return control, nil
}

// ReleaseRiskControl 解除风控（管理员直接解除或申诉通过）。
func ReleaseRiskControl(id int, adminId int, note string, now time.Time) error {
	control := &RiskControl{}
	if err := DB.First(control, id).Error; err != nil {
		return err
	}
	if control.Status == RiskStatusReleased {
		return errors.New("this risk control has already been released")
	}
	if err := DB.Model(control).Updates(map[string]any{
		"status":      RiskStatusReleased,
		"released_at": now.Unix(),
		"handled_by":  adminId,
		"review_note": truncate(note, 255),
	}).Error; err != nil {
		return err
	}
	return nil
}

// SubmitRiskAppeal 用户提交解除申请。
func SubmitRiskAppeal(userId int, reason string, now time.Time) (*RiskControl, error) {
	control := &RiskControl{}
	err := DB.Where("user_id = ? AND status = ?", userId, RiskStatusActive).
		Order("id desc").First(control).Error
	if err != nil {
		return nil, errors.New("you have no active risk control to appeal")
	}
	if err := DB.Model(control).Updates(map[string]any{
		"status":        RiskStatusAppealPending,
		"appeal_reason": truncate(reason, 255),
		"appealed_at":   now.Unix(),
	}).Error; err != nil {
		return nil, err
	}
	return control, nil
}

// ReviewRiskAppeal 审批申诉：通过则解除风控，拒绝则保持禁用。
func ReviewRiskAppeal(id int, approve bool, note string, adminId int, now time.Time) error {
	control := &RiskControl{}
	if err := DB.First(control, id).Error; err != nil {
		return err
	}
	if control.Status != RiskStatusAppealPending {
		return errors.New("this risk control has no pending appeal")
	}
	if approve {
		return ReleaseRiskControl(id, adminId, note, now)
	}
	return DB.Model(control).Updates(map[string]any{
		"status":      RiskStatusAppealRejected,
		"handled_by":  adminId,
		"review_note": truncate(note, 255),
	}).Error
}

// ListRiskEvents 分页查询异常事件。
func ListRiskEvents(startIdx, num int) ([]RiskEvent, int64, error) {
	query := DB.Model(&RiskEvent{})
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	events := make([]RiskEvent, 0)
	if err := query.Order("id desc").Limit(num).Offset(startIdx).Find(&events).Error; err != nil {
		return nil, 0, err
	}
	return events, total, nil
}

// ListRiskControls 分页查询风控处置单，status 为空表示全部。
func ListRiskControls(status string, startIdx, num int) ([]RiskControl, int64, error) {
	query := DB.Model(&RiskControl{})
	switch strings.TrimSpace(status) {
	case "active":
		query = query.Where("status IN ?", []int{RiskStatusActive})
	case "appeal":
		query = query.Where("status = ?", RiskStatusAppealPending)
	case "released":
		query = query.Where("status = ?", RiskStatusReleased)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	items := make([]RiskControl, 0)
	if err := query.Order("id desc").Limit(num).Offset(startIdx).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// GetRiskControlForUser 返回用户当前的风控单。
func GetRiskControlForUser(userId int) (*RiskControl, error) {
	control := &RiskControl{}
	err := DB.Where("user_id = ?", userId).Order("id desc").First(control).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return control, nil
}

// RiskBoardStats 是风控大板的汇总数据。
type RiskBoardStats struct {
	TodayEvents    int64 `json:"today_events"`
	ActiveControls int64 `json:"active_controls"`
	PendingAppeals int64 `json:"pending_appeals"`
	ReleasedTotal  int64 `json:"released_total"`
	ScannedMinutes int64 `json:"scanned_minutes"`
}

// GetRiskBoardStats 统计大板数据。
func GetRiskBoardStats(now time.Time) (RiskBoardStats, error) {
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()
	stats := RiskBoardStats{}
	if err := DB.Model(&RiskEvent{}).Where("created_at >= ?", dayStart).Count(&stats.TodayEvents).Error; err != nil {
		return stats, err
	}
	if err := DB.Model(&RiskControl{}).
		Where("status IN ?", []int{RiskStatusActive, RiskStatusAppealPending, RiskStatusAppealRejected}).
		Count(&stats.ActiveControls).Error; err != nil {
		return stats, err
	}
	if err := DB.Model(&RiskControl{}).Where("status = ?", RiskStatusAppealPending).Count(&stats.PendingAppeals).Error; err != nil {
		return stats, err
	}
	if err := DB.Model(&RiskControl{}).Where("status = ?", RiskStatusReleased).Count(&stats.ReleasedTotal).Error; err != nil {
		return stats, err
	}
	return stats, nil
}

// ListRiskNotices 返回全站可见的处置结果（脱敏后由上层处理）。
func ListRiskNotices(limit int) ([]RiskControl, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	items := make([]RiskControl, 0)
	err := DB.Where("status IN ?", []int{RiskStatusReleased, RiskStatusActive, RiskStatusAppealRejected}).
		Order("id desc").Limit(limit).Find(&items).Error
	return items, err
}

func truncate(text string, limit int) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) > limit {
		return string(runes[:limit])
	}
	return string(runes)
}
