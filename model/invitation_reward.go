package model

import (
	"errors"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UserActivityDay 记录某个用户在某一天（本地时区 YYYY-MM-DD）产生过中继请求。
// 达标奖励用它统计「指定天数内使用 token 的天数」，与签到记录取并集。
type UserActivityDay struct {
	Id        int    `json:"id" gorm:"primaryKey;autoIncrement"`
	UserId    int    `json:"user_id" gorm:"not null;uniqueIndex:idx_user_activity_day"`
	Day       string `json:"day" gorm:"type:varchar(10);not null;uniqueIndex:idx_user_activity_day"`
	CreatedAt int64  `json:"created_at" gorm:"bigint"`
}

func (UserActivityDay) TableName() string {
	return "user_activity_days"
}

// RecordUserActivityDay 记下用户当天的活跃，重复写入由唯一索引忽略。
func RecordUserActivityDay(userId int, day string) error {
	if userId <= 0 || day == "" {
		return errors.New("invalid user activity day")
	}
	return DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&UserActivityDay{
		UserId:    userId,
		Day:       day,
		CreatedAt: common.GetTimestamp(),
	}).Error
}

// CountUserActivityDays 统计用户在 sinceDay（含）之后使用 token 的天数。
func CountUserActivityDays(userId int, sinceDay string) (int64, error) {
	var count int64
	err := DB.Model(&UserActivityDay{}).
		Where("user_id = ? AND day >= ?", userId, sinceDay).
		Count(&count).Error
	return count, err
}

// ListUserActiveDays 返回用户在某天之后使用 token 的日期列表。
func ListUserActiveDays(userId int, sinceDay string) ([]string, error) {
	var days []string
	err := DB.Model(&UserActivityDay{}).
		Where("user_id = ? AND day >= ?", userId, sinceDay).
		Order("day asc").
		Pluck("day", &days).Error
	return days, err
}

// CountUserCheckinDays 统计用户在 sinceDay（含）之后的签到天数。
func CountUserCheckinDays(userId int, sinceDay string) (int64, error) {
	var count int64
	err := DB.Model(&Checkin{}).
		Where("user_id = ? AND checkin_date >= ?", userId, sinceDay).
		Count(&count).Error
	return count, err
}

// ListUserCheckinDays 返回用户在某天之后的签到日期列表。
func ListUserCheckinDays(userId int, sinceDay string) ([]string, error) {
	var days []string
	err := DB.Model(&Checkin{}).
		Where("user_id = ? AND checkin_date >= ?", userId, sinceDay).
		Order("checkin_date asc").
		Pluck("checkin_date", &days).Error
	return days, err
}

// ListUserActiveDaysUnion 合并「使用 token 的天数」和「签到天数」，按日期去重。
func ListUserActiveDaysUnion(userId int, sinceDay string) ([]string, error) {
	activityDays, err := ListUserActiveDays(userId, sinceDay)
	if err != nil {
		return nil, err
	}
	checkinDays, err := ListUserCheckinDays(userId, sinceDay)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(activityDays)+len(checkinDays))
	merged := make([]string, 0, len(activityDays)+len(checkinDays))
	for _, day := range append(activityDays, checkinDays...) {
		if day == "" {
			continue
		}
		if _, exists := seen[day]; exists {
			continue
		}
		seen[day] = struct{}{}
		merged = append(merged, day)
	}
	return merged, nil
}

// UpdateUserLinuxDOTrustLevel 记录 LinuxDO 用户当前的信任等级，供达标奖励判断。
func UpdateUserLinuxDOTrustLevel(userId int, trustLevel int) error {
	if userId <= 0 {
		return errors.New("invalid user id")
	}
	return DB.Model(&User{}).Where("id = ?", userId).
		Update("linux_do_trust_level", trustLevel).Error
}

// FindRewardInvitationCodeForUser 返回用户已获得的达标邀请码（每用户最多一枚）。
func FindRewardInvitationCodeForUser(userId int) (*InvitationCode, error) {
	invitationCode := &InvitationCode{}
	err := DB.Where("granted_to_user_id = ? AND source = ?", userId, InvitationCodeSourceReward).
		Order("id desc").First(invitationCode).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return invitationCode, nil
}

// CreateRewardInvitationCode 为达标用户生成一枚来源为 reward 的邀请码。
func CreateRewardInvitationCode(userId int, note string, expiredTime int64) (*InvitationCode, error) {
	if userId <= 0 {
		return nil, errors.New("invalid user id")
	}
	cleanNote, err := normalizeInvitationCodeNote(note)
	if err != nil {
		return nil, err
	}
	now := common.GetTimestamp()
	var code string
	for range 8 {
		candidate := normalizeInvitationCode(common.GetRandomString(InvitationCodeLength))
		if candidate == "" {
			continue
		}
		code = candidate
		break
	}
	if code == "" {
		return nil, errors.New("failed to generate a reward invitation code, please retry")
	}
	invitationCode := &InvitationCode{
		Code:            code,
		Status:          InvitationCodeStatusEnabled,
		Note:            strings.TrimSpace(cleanNote),
		CreatedTime:     now,
		ExpiredTime:     expiredTime,
		Source:          InvitationCodeSourceReward,
		GrantedToUserId: userId,
	}
	if err := DB.Create(invitationCode).Error; err != nil {
		return nil, err
	}
	return invitationCode, nil
}

// ListUserIdsWithoutRewardCode 返回尚未获得达标邀请码的用户 ID，供批量检查使用。
func ListUserIdsWithoutRewardCode(limit int) ([]int, error) {
	if limit <= 0 {
		limit = 500
	}
	var ids []int
	err := DB.Model(&User{}).
		Where("status = ?", common.UserStatusEnabled).
		Where("id NOT IN (?)", DB.Model(&InvitationCode{}).
			Select("granted_to_user_id").
			Where("source = ?", InvitationCodeSourceReward)).
		Order("id asc").Limit(limit).Pluck("id", &ids).Error
	return ids, err
}

// InvitationRewardCodeRow 是用户「领取记录」里的一行达标邀请码。
type InvitationRewardCodeRow struct {
	Id              int    `json:"id"`
	Code            string `json:"code"`
	Status          int    `json:"status"`
	CreatedTime     int64  `json:"created_time"`
	UsedTime        int64  `json:"used_time"`
	ExpiredTime     int64  `json:"expired_time"`
	UsedByUserId    int    `json:"used_by_user_id"`
	UsedByUsername  string `json:"used_by_username"`
	UsedByCreatedAt int64  `json:"used_by_created_at"`
}

// ListRewardCodesForUser 返回用户领取过的达标邀请码（含邀请到的人的账号信息）。
func ListRewardCodesForUser(userId int) ([]InvitationRewardCodeRow, error) {
	codes := make([]InvitationCode, 0)
	if err := DB.Where("granted_to_user_id = ? AND source = ?", userId, InvitationCodeSourceReward).
		Order("id desc").Find(&codes).Error; err != nil {
		return nil, err
	}
	rows := make([]InvitationRewardCodeRow, 0, len(codes))
	for _, code := range codes {
		row := InvitationRewardCodeRow{
			Id:           code.Id,
			Code:         code.Code,
			Status:       code.Status,
			CreatedTime:  code.CreatedTime,
			UsedTime:     code.UsedTime,
			ExpiredTime:  code.ExpiredTime,
			UsedByUserId: code.UsedByUserId,
		}
		if code.UsedByUserId > 0 {
			invitee := &User{}
			if err := DB.Select("id", "username", "created_at").First(invitee, code.UsedByUserId).Error; err == nil {
				row.UsedByUsername = invitee.Username
				row.UsedByCreatedAt = invitee.CreatedAt
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// LastRewardGrantTime 返回用户最近一次领取达标邀请码的时间（无记录返回 0）。
func LastRewardGrantTime(userId int) (int64, error) {
	var createdTime int64
	err := DB.Model(&InvitationCode{}).
		Where("granted_to_user_id = ? AND source = ?", userId, InvitationCodeSourceReward).
		Select("COALESCE(MAX(created_time), 0)").
		Scan(&createdTime).Error
	return createdTime, err
}

// CountUnusedRewardCodes 统计用户当前仍可用（未使用）的达标邀请码数量。
func CountUnusedRewardCodes(userId int) (int64, error) {
	var count int64
	err := DB.Model(&InvitationCode{}).
		Where("granted_to_user_id = ? AND source = ? AND status = ?", userId, InvitationCodeSourceReward, InvitationCodeStatusEnabled).
		Count(&count).Error
	return count, err
}

// CountUserTokenCalls 统计用户在 since 之后成功调用 token 的次数（消费日志条数）。
func CountUserTokenCalls(userId int, since int64) (int64, error) {
	var count int64
	err := LOG_DB.Model(&Log{}).
		Where("user_id = ? AND type = ? AND created_at >= ?", userId, LogTypeConsume, since).
		Count(&count).Error
	return count, err
}

// InvitationRewardOverview 是一行「达标状态」记录，供管理端展示。
type InvitationRewardOverview struct {
	UserId            int    `json:"user_id"`
	Username          string `json:"username"`
	Email             string `json:"email"`
	Role              int    `json:"role"`
	Status            int    `json:"status"`
	LinuxDOId         string `json:"linux_do_id"`
	LinuxDOTrustLevel int    `json:"linux_do_trust_level"`
	RegisterTime      int64  `json:"register_time"`
	RegisterDays      int    `json:"register_days"`
	CheckinDays       int    `json:"checkin_days"`
	ActivityDays      int    `json:"activity_days"`
	ActiveDays        int    `json:"active_days"`
	// TokenCalls 是统计窗口内成功调用 token 的次数
	TokenCalls      int    `json:"token_calls"`
	TokenWindowDays int    `json:"token_window_days"`
	Eligible        bool   `json:"eligible"`
	Missing         string `json:"missing"`
	// MissingConditions 是未满足条件（key + 参数），前端按语言渲染
	MissingConditions []RewardCondition `json:"missing_conditions"`
	RewardCode        string            `json:"reward_code"`
	RewardCodeStatus  int               `json:"reward_code_status"`
	RewardGrantedAt   int64             `json:"reward_granted_at"`
}

// RewardCondition 是可翻译的达标条件（key 为前端 i18n 键）。
type RewardCondition struct {
	Key    string         `json:"key"`
	Params map[string]any `json:"params,omitempty"`
}

// QueryUsersForInvitationReward 分页查询用于达标状态展示的用户。
// filter 取值：all（默认）、eligible、granted。
func QueryUsersForInvitationReward(keyword string, filter string, startIdx int, num int) ([]User, int64, error) {
	query := DB.Model(&User{})
	keyword = strings.TrimSpace(keyword)
	if keyword != "" {
		query = query.Where("username LIKE ? OR email LIKE ? OR linux_do_id LIKE ?",
			keyword+"%", keyword+"%", keyword+"%")
	}
	switch strings.TrimSpace(filter) {
	case "granted":
		query = query.Where("id IN (?)", DB.Model(&InvitationCode{}).
			Select("granted_to_user_id").Where("source = ?", InvitationCodeSourceReward))
	default:
		// eligible 需要按规则计算，交给上层过滤
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var users []User
	if err := query.Order("id desc").Limit(num).Offset(startIdx).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// BuildInvitationRewardOverview 组装单个用户的达标状态。
// rules 由调用方从选项快照中读取，避免在 model 层依赖 setting。
func BuildInvitationRewardOverview(user User, sinceDay string, now time.Time) (InvitationRewardOverview, error) {
	activeDays, err := ListUserActiveDaysUnion(user.Id, sinceDay)
	if err != nil {
		return InvitationRewardOverview{}, err
	}
	checkinDays, err := CountUserCheckinDays(user.Id, sinceDay)
	if err != nil {
		return InvitationRewardOverview{}, err
	}
	activityDays, err := CountUserActivityDays(user.Id, sinceDay)
	if err != nil {
		return InvitationRewardOverview{}, err
	}
	tokenWindow := common.InvitationRewardTokenWindowDays
	if tokenWindow <= 0 {
		tokenWindow = 30
	}
	tokenCalls, err := CountUserTokenCalls(user.Id, now.Unix()-int64(tokenWindow)*86400)
	if err != nil {
		return InvitationRewardOverview{}, err
	}
	rewardCode, err := FindRewardInvitationCodeForUser(user.Id)
	if err != nil {
		return InvitationRewardOverview{}, err
	}

	overview := InvitationRewardOverview{
		UserId:            user.Id,
		Username:          user.Username,
		Email:             user.Email,
		Role:              user.Role,
		Status:            user.Status,
		LinuxDOId:         user.LinuxDOId,
		LinuxDOTrustLevel: user.LinuxDOTrustLevel,
		RegisterTime:      user.CreatedAt,
		CheckinDays:       int(checkinDays),
		ActivityDays:      int(activityDays),
		ActiveDays:        len(activeDays),
		TokenCalls:        int(tokenCalls),
		TokenWindowDays:   tokenWindow,
	}
	if user.CreatedAt > 0 {
		overview.RegisterDays = int(now.Sub(time.Unix(user.CreatedAt, 0)).Hours() / 24)
		if overview.RegisterDays < 0 {
			overview.RegisterDays = 0
		}
	}
	if rewardCode != nil {
		overview.RewardCode = rewardCode.Code
		overview.RewardCodeStatus = rewardCode.Status
		overview.RewardGrantedAt = rewardCode.CreatedTime
	}
	return overview, nil
}
