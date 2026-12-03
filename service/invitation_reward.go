package service

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
)

// InvitationRewardRules 是达标发放邀请码的规则快照。
type InvitationRewardRules struct {
	Enabled              bool `json:"enabled"`
	MinLinuxDOTrustLevel int  `json:"min_linuxdo_trust_level"`
	MinRegisterDays      int  `json:"min_register_days"`
	ActiveWindowDays     int  `json:"active_window_days"`
	ActiveMinDays        int  `json:"active_min_days"`
	CodeExpireDays       int  `json:"code_expire_days"`
	CooldownDays         int  `json:"cooldown_days"`
	MaxUnused            int  `json:"max_unused"`
	RequireApproval      bool `json:"require_approval"`
	MinTokenCalls        int  `json:"min_token_calls"`
	TokenWindowDays      int  `json:"token_window_days"`
}

// InvitationRewardRulesSnapshot 读取当前规则；活跃窗口至少 1 天。
func InvitationRewardRulesSnapshot() InvitationRewardRules {
	window := common.InvitationRewardActiveWindowDays
	if window <= 0 {
		window = 30
	}
	maxUnused := common.InvitationRewardMaxUnused
	if maxUnused <= 0 {
		maxUnused = 1
	}
	tokenWindowDays := common.InvitationRewardTokenWindowDays
	if tokenWindowDays <= 0 {
		tokenWindowDays = 30
	}
	return InvitationRewardRules{
		Enabled:              common.InvitationRewardEnabled,
		MinLinuxDOTrustLevel: common.InvitationRewardMinLinuxDOTrustLevel,
		MinRegisterDays:      common.InvitationRewardMinRegisterDays,
		ActiveWindowDays:     window,
		ActiveMinDays:        common.InvitationRewardActiveMinDays,
		CodeExpireDays:       common.InvitationRewardCodeExpireDays,
		CooldownDays:         common.InvitationRewardCooldownDays,
		MaxUnused:            maxUnused,
		RequireApproval:      common.InvitationRewardRequireApproval,
		MinTokenCalls:        common.InvitationRewardMinTokenCalls,
		TokenWindowDays:      tokenWindowDays,
	}
}

// RecordUserActivityDay 记录用户当天活跃。
func RecordUserActivityDay(userId int, day string) error {
	return model.RecordUserActivityDay(userId, day)
}

// InvitationRewardStatus 是单个用户的达标判定结果。
type InvitationRewardStatus struct {
	model.InvitationRewardOverview
	Rules InvitationRewardRules `json:"rules"`
	// Codes 是该用户领取过的达标邀请码（含邀请到的人）
	Codes []model.InvitationRewardCodeRow `json:"codes"`
	// PendingRequest 是当前待审的申请单（审批模式下使用）
	PendingRequest *model.InvitationRequest `json:"pending_request,omitempty"`
	// Requests 是最近的申请记录
	Requests []model.InvitationRequest `json:"requests"`
	// CanClaim 表示当前是否还能领取；ClaimBlockReason 说明为什么不能领
	CanClaim         bool   `json:"can_claim"`
	ClaimBlockReason string `json:"claim_block_reason"`
	// ClaimBlockKey/ClaimBlockParams 供前端按语言渲染不能领取的原因
	ClaimBlockKey    string         `json:"claim_block_key"`
	ClaimBlockParams map[string]any `json:"claim_block_params,omitempty"`
	// NextAvailableAt 是冷却结束后可再次领取的时间戳（0 表示不受冷却限制）
	NextAvailableAt int64 `json:"next_available_at"`
	UnusedCount     int   `json:"unused_count"`
}

// EvaluateInvitationReward 计算用户的达标状态、领取记录与冷却情况。
func EvaluateInvitationReward(userId int) (InvitationRewardStatus, error) {
	rules := InvitationRewardRulesSnapshot()
	now := time.Now()
	since := now.AddDate(0, 0, -rules.ActiveWindowDays).Format("2006-01-02")

	user, err := model.GetUserById(userId, false)
	if err != nil {
		return InvitationRewardStatus{}, err
	}
	overview, err := model.BuildInvitationRewardOverview(*user, since, now)
	if err != nil {
		return InvitationRewardStatus{}, err
	}
	overview.Eligible, overview.Missing, overview.MissingConditions = judgeInvitationReward(overview, rules)

	codes, err := model.ListRewardCodesForUser(userId)
	if err != nil {
		return InvitationRewardStatus{}, err
	}
	status := InvitationRewardStatus{
		InvitationRewardOverview: overview,
		Rules:                    rules,
		Codes:                    codes,
	}
	pending, err := model.GetPendingInvitationRequest(userId)
	if err != nil {
		return InvitationRewardStatus{}, err
	}
	status.PendingRequest = pending
	requests, err := model.ListInvitationRequestsForUser(userId, 20)
	if err != nil {
		return InvitationRewardStatus{}, err
	}
	status.Requests = requests

	status.CanClaim, status.ClaimBlockReason, status.ClaimBlockKey, status.ClaimBlockParams, status.NextAvailableAt = judgeClaimPermission(userId, overview.Eligible, rules, now)
	if pending != nil {
		status.CanClaim = false
		status.ClaimBlockReason = "an invitation request is already awaiting review"
		status.ClaimBlockKey = "An invitation request is already awaiting review"
		status.ClaimBlockParams = nil
	}
	unused, err := model.CountUnusedRewardCodes(userId)
	if err != nil {
		return InvitationRewardStatus{}, err
	}
	status.UnusedCount = int(unused)
	return status, nil
}

// judgeClaimPermission 判断能否再领一枚：达标 + 未用满 + 冷却已过。
// 返回 (能否领取, 英文兜底原因, i18n key, key 参数, 下次可领时间)。
func judgeClaimPermission(userId int, eligible bool, rules InvitationRewardRules, now time.Time) (bool, string, string, map[string]any, int64) {
	if !rules.Enabled {
		return false, "automatic invitation code rewards are not enabled", "Automatic invitation code rewards are not enabled by administrator", nil, 0
	}
	unused, err := model.CountUnusedRewardCodes(userId)
	if err == nil && rules.MaxUnused > 0 && int(unused) >= rules.MaxUnused {
		params := map[string]any{"count": unused, "max": rules.MaxUnused}
		return false, fmt.Sprintf("you already hold %d unused invitation code(s)", unused),
			"You already hold {{count}} unused invitation code(s) (limit {{max}})", params, 0
	}
	lastGrant, err := model.LastRewardGrantTime(userId)
	if err != nil {
		lastGrant = 0
	}
	nextAvailableAt := int64(0)
	if rules.CooldownDays > 0 && lastGrant > 0 {
		nextAvailableAt = lastGrant + int64(rules.CooldownDays)*86400
		if now.Unix() < nextAvailableAt {
			remainDays := int(math.Ceil(float64(nextAvailableAt-now.Unix()) / 86400))
			params := map[string]any{"days": remainDays}
			return false, fmt.Sprintf("cooldown: %d day(s) left before claiming another code", remainDays),
				"Cooldown: {{days}} day(s) left before you can claim another code", params, nextAvailableAt
		}
	}
	if !eligible {
		return false, "requirements not met", "You have not met the invitation code requirements yet", nil, nextAvailableAt
	}
	return true, "", "", nil, nextAvailableAt
}

// JudgeInvitationRewardForAdmin 是 judgeInvitationReward 的导出版本，供管理端列表复用。
func JudgeInvitationRewardForAdmin(overview model.InvitationRewardOverview, rules InvitationRewardRules) (bool, string, []model.RewardCondition) {
	return judgeInvitationReward(overview, rules)
}

// judgeInvitationReward 返回是否达标、英文兜底原因与可翻译的条件列表。
func judgeInvitationReward(overview model.InvitationRewardOverview, rules InvitationRewardRules) (bool, string, []model.RewardCondition) {
	conditions := make([]model.RewardCondition, 0, 4)
	parts := make([]string, 0, 4)

	if rules.MinLinuxDOTrustLevel > 0 && overview.LinuxDOTrustLevel < rules.MinLinuxDOTrustLevel {
		conditions = append(conditions, model.RewardCondition{
			Key:    "LinuxDO level {{current}} is below the required {{required}}",
			Params: map[string]any{"current": overview.LinuxDOTrustLevel, "required": rules.MinLinuxDOTrustLevel},
		})
		parts = append(parts, fmt.Sprintf("LinuxDO trust level %d < required %d", overview.LinuxDOTrustLevel, rules.MinLinuxDOTrustLevel))
	}
	if rules.MinRegisterDays > 0 && overview.RegisterDays < rules.MinRegisterDays {
		conditions = append(conditions, model.RewardCondition{
			Key:    "Registered {{current}} days, requires {{required}} days",
			Params: map[string]any{"current": overview.RegisterDays, "required": rules.MinRegisterDays},
		})
		parts = append(parts, fmt.Sprintf("registered %d days < required %d days", overview.RegisterDays, rules.MinRegisterDays))
	}
	if rules.ActiveMinDays > 0 && overview.ActiveDays < rules.ActiveMinDays {
		conditions = append(conditions, model.RewardCondition{
			Key:    "Active {{current}} days within the last {{window}} days, requires {{required}} days",
			Params: map[string]any{"current": overview.ActiveDays, "window": rules.ActiveWindowDays, "required": rules.ActiveMinDays},
		})
		parts = append(parts, fmt.Sprintf("active %d days in the last %d days < required %d days", overview.ActiveDays, rules.ActiveWindowDays, rules.ActiveMinDays))
	}
	if rules.MinTokenCalls > 0 && overview.TokenCalls < rules.MinTokenCalls {
		conditions = append(conditions, model.RewardCondition{
			Key:    "{{current}} token calls within the last {{window}} days, requires at least {{required}}",
			Params: map[string]any{"current": overview.TokenCalls, "window": rules.TokenWindowDays, "required": rules.MinTokenCalls},
		})
		parts = append(parts, fmt.Sprintf("token calls %d in the last %d days < required %d", overview.TokenCalls, rules.TokenWindowDays, rules.MinTokenCalls))
	}
	if len(conditions) == 0 {
		return true, "", conditions
	}
	return false, strings.Join(parts, "; "), conditions
}

// GrantInvitationRewardIfEligible 在用户达标、未用满且冷却已过时发放一枚邀请码。
// 返回值 granted 表示本次是否真的发放。
func GrantInvitationRewardIfEligible(userId int) (InvitationRewardStatus, bool, error) {
	status, err := EvaluateInvitationReward(userId)
	if err != nil {
		return InvitationRewardStatus{}, false, err
	}
	if !status.CanClaim {
		return status, false, nil
	}

	expiredTime := int64(0)
	if status.Rules.CodeExpireDays > 0 {
		expiredTime = common.GetTimestamp() + int64(status.Rules.CodeExpireDays)*86400
	}
	note := fmt.Sprintf("达标自动发放：%s", status.Username)
	code, err := model.CreateRewardInvitationCode(userId, note, expiredTime)
	if err != nil {
		return status, false, err
	}
	status.RewardCode = code.Code
	status.RewardCodeStatus = code.Status
	status.RewardGrantedAt = code.CreatedTime
	common.SysLog(common.LogText("granted invitation code %s to user %d for meeting the reward rules", code.Code, userId))
	if refreshed, refreshErr := EvaluateInvitationReward(userId); refreshErr == nil {
		refreshed.RewardCode = code.Code
		return refreshed, true, nil
	}
	return status, true, nil
}

// SubmitInvitationRequest 在审批模式下提交申请；自动模式直接发码。
// 返回值 granted 表示是否已发放邀请码，request 是新建的申请单（审批模式）。
func SubmitInvitationRequest(userId int, reason string) (InvitationRewardStatus, *model.InvitationRequest, bool, error) {
	status, err := EvaluateInvitationReward(userId)
	if err != nil {
		return InvitationRewardStatus{}, nil, false, err
	}
	if !status.Rules.Enabled {
		return status, nil, false, errors.New("automatic invitation code rewards are not enabled")
	}
	if status.PendingRequest != nil {
		return status, nil, false, model.ErrInvitationRequestPending
	}
	if !status.CanClaim {
		return status, nil, false, errors.New(status.ClaimBlockReason)
	}

	if status.Rules.RequireApproval {
		snapshot, marshalErr := common.Marshal(status.InvitationRewardOverview)
		if marshalErr != nil {
			return status, nil, false, marshalErr
		}
		request, createErr := model.CreateInvitationRequest(userId, reason, string(snapshot))
		if createErr != nil {
			return status, nil, false, createErr
		}
		status.PendingRequest = request
		status.CanClaim = false
		status.ClaimBlockReason = "an invitation request is already awaiting review"
		return status, request, false, nil
	}

	granted, ok, err := GrantInvitationRewardIfEligible(userId)
	if err != nil {
		return status, nil, false, err
	}
	return granted, nil, ok, nil
}

// ReviewInvitationRequest 审批通过/拒绝；通过时按规则生成邀请码。
func ReviewInvitationRequest(requestId int, reviewerId int, approve bool, note string) (*model.InvitationRequest, *model.InvitationCode, error) {
	if approve {
		request, err := model.GetInvitationRequestById(requestId)
		if err != nil {
			return nil, nil, err
		}
		rules := InvitationRewardRulesSnapshot()
		expiredTime := int64(0)
		if rules.CodeExpireDays > 0 {
			expiredTime = common.GetTimestamp() + int64(rules.CodeExpireDays)*86400
		}
		user, err := model.GetUserById(request.UserId, false)
		if err != nil {
			return nil, nil, err
		}
		code, err := model.CreateRewardInvitationCode(request.UserId, fmt.Sprintf("审批通过（申请 #%d）：%s", request.Id, user.Username), expiredTime)
		if err != nil {
			return nil, nil, err
		}
		updated, err := model.ApproveInvitationRequest(requestId, reviewerId, code, note)
		if err != nil {
			return nil, nil, err
		}
		return updated, code, nil
	}

	request, err := model.RejectInvitationRequest(requestId, reviewerId, note)
	if err != nil {
		return nil, nil, err
	}
	return request, nil, nil
}

// GrantInvitationRewardsForUsers 批量检查并发放，返回发放成功的用户与邀请码。
func GrantInvitationRewardsForUsers(userIds []int) ([]InvitationRewardStatus, error) {
	if len(userIds) == 0 {
		return nil, errors.New("no user selected")
	}
	granted := make([]InvitationRewardStatus, 0, len(userIds))
	for _, userId := range userIds {
		status, ok, err := GrantInvitationRewardIfEligible(userId)
		if err != nil {
			return granted, err
		}
		if ok {
			granted = append(granted, status)
		}
	}
	return granted, nil
}
