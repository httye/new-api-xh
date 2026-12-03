package model

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"

	"gorm.io/gorm"
)

const (
	InvitationCodeStatusEnabled  = 1
	InvitationCodeStatusUsed     = 2
	InvitationCodeStatusDisabled = 3

	InvitationCodeLength       = 16
	InvitationCodeMaxBatchSize = 100
	InvitationCodeNoteMaxRunes = 255
)

var (
	ErrInvitationCodeInvalid  = errors.New("invitation code is invalid")
	ErrInvitationCodeUsed     = errors.New("invitation code has been used")
	ErrInvitationCodeExpired  = errors.New("invitation code has expired")
	ErrInvitationCodeDisabled = errors.New("invitation code has been disabled")
)

const (
	// InvitationCodeSourceAdmin 表示管理员手动生成的邀请码。
	InvitationCodeSourceAdmin = "admin"
	// InvitationCodeSourceReward 表示达标自动发放的邀请码。
	InvitationCodeSourceReward = "reward"
)

// InvitationCode 是注册邀请码。开启“必须邀请码注册”后，每个新账号都必须
// 消耗一枚可用邀请码；占用动作是带条件的单条 UPDATE，因此并发注册同一枚
// 邀请码时只有一次能够成功。
type InvitationCode struct {
	Id           int    `json:"id"`
	Code         string `json:"code" gorm:"type:varchar(32);uniqueIndex"`
	Status       int    `json:"status" gorm:"type:int;default:1;index"`
	Note         string `json:"note" gorm:"type:varchar(255)"`
	CreatedBy    int    `json:"created_by" gorm:"type:int;index"`
	UsedByUserId int    `json:"used_by_user_id" gorm:"type:int;index"`
	CreatedTime  int64  `json:"created_time" gorm:"bigint;index"`
	UsedTime     int64  `json:"used_time" gorm:"bigint"`
	// Source 记录来源：admin 手动生成 / reward 达标自动发放
	Source string `json:"source" gorm:"type:varchar(16);default:'admin';index"`
	// GrantedToUserId 是达标发放时获得邀请码的用户
	GrantedToUserId int `json:"granted_to_user_id" gorm:"type:int;index"`
	// ExpiredTime 为 0 表示永不过期
	ExpiredTime int64 `json:"expired_time" gorm:"bigint"`
}

func normalizeInvitationCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// normalizeInvitationExpiredTime 校验并归一化过期时间（0 表示不过期）。
func normalizeInvitationExpiredTime(expiredTime int64) (int64, error) {
	if expiredTime < 0 {
		return 0, errors.New("invitation code expiration time cannot be negative")
	}
	now := common.GetTimestamp()
	if expiredTime != 0 && expiredTime <= now {
		return 0, errors.New("invitation code expiration time must be in the future")
	}
	return expiredTime, nil
}

func normalizeInvitationCodeNote(note string) (string, error) {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > InvitationCodeNoteMaxRunes {
		return "", errors.New("invitation code note is too long")
	}
	return note, nil
}

// GenerateInvitationCodes 批量生成邀请码，返回生成成功的邀请码字符串。
func GenerateInvitationCodes(count int, note string, expiredTime int64, createdBy int) ([]string, error) {
	if count < 1 || count > InvitationCodeMaxBatchSize {
		return nil, errors.New("invitation code count must be between 1 and 100")
	}
	cleanNote, err := normalizeInvitationCodeNote(note)
	if err != nil {
		return nil, err
	}
	cleanExpiredTime, err := normalizeInvitationExpiredTime(expiredTime)
	if err != nil {
		return nil, err
	}

	now := common.GetTimestamp()
	seen := make(map[string]struct{}, count)
	codes := make([]InvitationCode, 0, count)
	generated := make([]string, 0, count)
	for range count {
		var code string
		for range 8 {
			candidate := normalizeInvitationCode(common.GetRandomString(InvitationCodeLength))
			if _, exists := seen[candidate]; exists {
				continue
			}
			code = candidate
			break
		}
		if code == "" {
			return nil, errors.New("failed to generate a unique invitation code, please retry")
		}
		seen[code] = struct{}{}
		codes = append(codes, InvitationCode{
			Code:        code,
			Status:      InvitationCodeStatusEnabled,
			Note:        cleanNote,
			CreatedBy:   createdBy,
			CreatedTime: now,
			ExpiredTime: cleanExpiredTime,
			Source:      InvitationCodeSourceAdmin,
		})
		generated = append(generated, code)
	}
	if err := DB.CreateInBatches(&codes, InvitationCodeMaxBatchSize).Error; err != nil {
		return nil, err
	}
	return generated, nil
}

// SearchInvitationCodes 按关键字与状态分页查询邀请码。
// status 取值：1 可用、2 已使用、3 已停用、expired 已过期、空表示全部。
func SearchInvitationCodes(keyword string, status string, startIdx int, num int) (invitationCodes []*InvitationCode, total int64, err error) {
	query := DB.Model(&InvitationCode{})

	keyword = strings.TrimSpace(keyword)
	if keyword != "" {
		if id, err := strconv.Atoi(keyword); err == nil {
			query = query.Where("id = ? OR code LIKE ? OR note LIKE ?", id, keyword+"%", keyword+"%")
		} else {
			query = query.Where("code LIKE ? OR note LIKE ?", keyword+"%", keyword+"%")
		}
	}

	now := common.GetTimestamp()
	switch strings.TrimSpace(status) {
	case "expired":
		query = query.Where(
			"status = ? AND expired_time != 0 AND expired_time < ?",
			InvitationCodeStatusEnabled,
			now,
		)
	case strconv.Itoa(InvitationCodeStatusEnabled):
		query = query.Where(
			"status = ? AND (expired_time = 0 OR expired_time >= ?)",
			InvitationCodeStatusEnabled,
			now,
		)
	case strconv.Itoa(InvitationCodeStatusUsed):
		query = query.Where("status = ?", InvitationCodeStatusUsed)
	case strconv.Itoa(InvitationCodeStatusDisabled):
		query = query.Where("status = ?", InvitationCodeStatusDisabled)
	}

	if err = query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err = query.Order("id desc").Limit(num).Offset(startIdx).Find(&invitationCodes).Error; err != nil {
		return nil, 0, err
	}
	return invitationCodes, total, nil
}

func GetInvitationCodeById(id int) (*InvitationCode, error) {
	if id <= 0 {
		return nil, errors.New("invalid invitation code id")
	}
	invitationCode := &InvitationCode{}
	if err := DB.Where("id = ?", id).First(invitationCode).Error; err != nil {
		return nil, err
	}
	return invitationCode, nil
}

// UpdateInvitationCode 更新邀请码的状态、备注或过期时间。已使用的邀请码不能
// 再被改回可用，避免同一枚邀请码被重复消耗。
func UpdateInvitationCode(id int, status *int, note *string, expiredTime *int64) error {
	fields := map[string]any{}
	if status != nil {
		if *status != InvitationCodeStatusEnabled && *status != InvitationCodeStatusDisabled && *status != InvitationCodeStatusUsed {
			return errors.New("invalid invitation code status")
		}
		fields["status"] = *status
	}
	if note != nil {
		cleanNote, err := normalizeInvitationCodeNote(*note)
		if err != nil {
			return err
		}
		fields["note"] = cleanNote
	}
	if expiredTime != nil {
		cleanExpiredTime, err := normalizeInvitationExpiredTime(*expiredTime)
		if err != nil {
			return err
		}
		fields["expired_time"] = cleanExpiredTime
	}
	if len(fields) == 0 {
		return errors.New("no invitation code field to update")
	}

	return DB.Transaction(func(tx *gorm.DB) error {
		invitationCode := &InvitationCode{}
		if err := lockForUpdate(tx).Where("id = ?", id).First(invitationCode).Error; err != nil {
			return err
		}
		if invitationCode.Status == InvitationCodeStatusUsed {
			if status != nil && *status != InvitationCodeStatusUsed {
				return ErrInvitationCodeUsed
			}
			if expiredTime != nil {
				return ErrInvitationCodeUsed
			}
		}
		return tx.Model(&InvitationCode{}).Where("id = ?", id).Updates(fields).Error
	})
}

func DeleteInvitationCodeById(id int) error {
	if id <= 0 {
		return errors.New("invalid invitation code id")
	}
	return DB.Where("id = ?", id).Delete(&InvitationCode{}).Error
}

// BatchDeleteInvitationCodes 一次性删除选中的邀请码。
func BatchDeleteInvitationCodes(ids []int) (int64, error) {
	if len(ids) == 0 || len(ids) > 1000 {
		return 0, errors.New("select between 1 and 1000 invitation codes")
	}
	for _, id := range ids {
		if id <= 0 {
			return 0, errors.New("invitation code ids must be positive")
		}
	}
	result := DB.Where("id IN ?", ids).Delete(&InvitationCode{})
	return result.RowsAffected, result.Error
}

// describeInvitationCodeFailure 根据邀请码当前状态给出具体失败原因。
func describeInvitationCodeFailure(invitationCode *InvitationCode, now int64) error {
	if invitationCode.Status == InvitationCodeStatusUsed {
		return ErrInvitationCodeUsed
	}
	if invitationCode.Status == InvitationCodeStatusDisabled {
		return ErrInvitationCodeDisabled
	}
	if invitationCode.ExpiredTime != 0 && invitationCode.ExpiredTime <= now {
		return ErrInvitationCodeExpired
	}
	return ErrInvitationCodeInvalid
}

// ClaimInvitationCode 以“条件更新”方式原子占用一枚可用邀请码，占用成功后
// 该邀请码立即变为已使用状态，避免并发注册重复使用同一枚邀请码。
func ClaimInvitationCode(code string) (*InvitationCode, error) {
	cleanCode := normalizeInvitationCode(code)
	if cleanCode == "" {
		return nil, ErrInvitationCodeInvalid
	}
	now := common.GetTimestamp()
	result := DB.Model(&InvitationCode{}).
		Where("code = ? AND status = ? AND (expired_time = 0 OR expired_time > ?)", cleanCode, InvitationCodeStatusEnabled, now).
		Updates(map[string]any{
			"status":    InvitationCodeStatusUsed,
			"used_time": now,
		})
	if result.Error != nil {
		return nil, result.Error
	}

	invitationCode := &InvitationCode{}
	if err := DB.Where("code = ?", cleanCode).First(invitationCode).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvitationCodeInvalid
		}
		return nil, err
	}
	if result.RowsAffected == 0 {
		return nil, describeInvitationCodeFailure(invitationCode, now)
	}
	return invitationCode, nil
}

// BindInvitationCodeToUser 记录邀请码的实际使用人。
func BindInvitationCodeToUser(code string, userId int) error {
	cleanCode := normalizeInvitationCode(code)
	if cleanCode == "" || userId <= 0 {
		return errors.New("invalid invitation code binding")
	}
	return DB.Model(&InvitationCode{}).
		Where("code = ?", cleanCode).
		Update("used_by_user_id", userId).Error
}

// ReleaseInvitationCode 在注册后续步骤失败时归还邀请码；只有尚未绑定使用人
// 的邀请码会被归还，避免误放已完成的注册。
func ReleaseInvitationCode(code string) error {
	cleanCode := normalizeInvitationCode(code)
	if cleanCode == "" {
		return ErrInvitationCodeInvalid
	}
	return DB.Model(&InvitationCode{}).
		Where("code = ? AND used_by_user_id = 0", cleanCode).
		Updates(map[string]any{
			"status":    InvitationCodeStatusEnabled,
			"used_time": 0,
		}).Error
}
