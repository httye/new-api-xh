package model

import (
	"errors"
	"strings"

	"github.com/QuantumNous/new-api/common"

	"gorm.io/gorm"
)

const (
	InvitationRequestStatusPending  = 1
	InvitationRequestStatusApproved = 2
	InvitationRequestStatusRejected = 3
)

var (
	ErrInvitationRequestPending = errors.New("an invitation request is already pending")
)

// InvitationRequest 是用户提交的邀请码申请单，管理员审批通过后发放邀请码。
type InvitationRequest struct {
	Id         int    `json:"id"`
	UserId     int    `json:"user_id" gorm:"not null;index"`
	Status     int    `json:"status" gorm:"type:int;default:1;index"`
	Reason     string `json:"reason" gorm:"type:varchar(255)"`
	ReviewNote string `json:"review_note" gorm:"type:varchar(255)"`
	ReviewedBy int    `json:"reviewed_by" gorm:"type:int;index"`
	ReviewedAt int64  `json:"reviewed_at" gorm:"bigint"`
	CodeId     int    `json:"code_id" gorm:"type:int;index"`
	Code       string `json:"code" gorm:"type:varchar(32)"`
	Snapshot   string `json:"snapshot" gorm:"type:text"`
	CreatedAt  int64  `json:"created_at" gorm:"bigint;index"`
}

func (InvitationRequest) TableName() string {
	return "invitation_requests"
}

// InvitationRequestRow 是给前端展示的申请单（带用户名）。
type InvitationRequestRow struct {
	InvitationRequest
	Username       string `json:"username"`
	LinuxDOId      string `json:"linux_do_id"`
	TrustLevel     int    `json:"linux_do_trust_level"`
	RegisterDays   int    `json:"register_days"`
	ActiveDays     int    `json:"active_days"`
	ApplicantEmail string `json:"email"`
}

// CreateInvitationRequest 创建申请单；同一用户同时只能有一条待审申请。
func CreateInvitationRequest(userId int, reason string, snapshot string) (*InvitationRequest, error) {
	if userId <= 0 {
		return nil, errors.New("invalid user id")
	}
	existing, err := GetPendingInvitationRequest(userId)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrInvitationRequestPending
	}
	request := &InvitationRequest{
		UserId:    userId,
		Status:    InvitationRequestStatusPending,
		Reason:    strings.TrimSpace(reason),
		Snapshot:  snapshot,
		CreatedAt: common.GetTimestamp(),
	}
	if len([]rune(request.Reason)) > 255 {
		request.Reason = string([]rune(request.Reason)[:255])
	}
	if err := DB.Create(request).Error; err != nil {
		return nil, err
	}
	return request, nil
}

// GetPendingInvitationRequest 返回用户当前待审的申请单（没有则 nil）。
func GetPendingInvitationRequest(userId int) (*InvitationRequest, error) {
	request := &InvitationRequest{}
	err := DB.Where("user_id = ? AND status = ?", userId, InvitationRequestStatusPending).
		Order("id desc").First(request).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return request, nil
}

// ListInvitationRequestsForUser 返回用户自己的申请记录。
func ListInvitationRequestsForUser(userId int, limit int) ([]InvitationRequest, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	requests := make([]InvitationRequest, 0)
	err := DB.Where("user_id = ?", userId).Order("id desc").Limit(limit).Find(&requests).Error
	return requests, err
}

// CountPendingInvitationRequests 统计待审数量。
func CountPendingInvitationRequests() (int64, error) {
	var count int64
	err := DB.Model(&InvitationRequest{}).Where("status = ?", InvitationRequestStatusPending).Count(&count).Error
	return count, err
}

// ListInvitationRequestsForAdmin 分页查询申请单。
func ListInvitationRequestsForAdmin(keyword string, status string, startIdx int, num int) ([]InvitationRequestRow, int64, error) {
	query := DB.Model(&InvitationRequest{})
	keyword = strings.TrimSpace(keyword)
	switch strings.TrimSpace(status) {
	case "pending", "1":
		query = query.Where("status = ?", InvitationRequestStatusPending)
	case "approved", "2":
		query = query.Where("status = ?", InvitationRequestStatusApproved)
	case "rejected", "3":
		query = query.Where("status = ?", InvitationRequestStatusRejected)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	requests := make([]InvitationRequest, 0)
	if err := query.Order("id desc").Limit(num).Offset(startIdx).Find(&requests).Error; err != nil {
		return nil, 0, err
	}

	rows := make([]InvitationRequestRow, 0, len(requests))
	for _, request := range requests {
		row := InvitationRequestRow{InvitationRequest: request}
		user := &User{}
		if err := DB.Select("id", "username", "email", "linux_do_id", "linux_do_trust_level", "created_at").
			First(user, request.UserId).Error; err == nil {
			row.Username = user.Username
			row.ApplicantEmail = user.Email
			row.LinuxDOId = user.LinuxDOId
			row.TrustLevel = user.LinuxDOTrustLevel
			if user.CreatedAt > 0 {
				row.RegisterDays = int(float64(common.GetTimestamp()-user.CreatedAt) / 86400)
			}
		}
		if keyword != "" && !strings.Contains(strings.ToLower(row.Username), strings.ToLower(keyword)) {
			continue
		}
		rows = append(rows, row)
	}
	return rows, total, nil
}

// GetInvitationRequestById 按 ID 取申请单。
func GetInvitationRequestById(id int) (*InvitationRequest, error) {
	request := &InvitationRequest{}
	if err := DB.First(request, id).Error; err != nil {
		return nil, err
	}
	return request, nil
}

// RejectInvitationRequest 拒绝申请（需填写原因）。
func RejectInvitationRequest(id int, reviewerId int, note string) (*InvitationRequest, error) {
	note = strings.TrimSpace(note)
	if note == "" {
		return nil, errors.New("a rejection reason is required")
	}
	if len([]rune(note)) > 255 {
		note = string([]rune(note)[:255])
	}
	request, err := GetInvitationRequestById(id)
	if err != nil {
		return nil, err
	}
	if request.Status != InvitationRequestStatusPending {
		return nil, errors.New("this request has already been reviewed")
	}
	if err := DB.Model(request).Updates(map[string]any{
		"status":      InvitationRequestStatusRejected,
		"review_note": note,
		"reviewed_by": reviewerId,
		"reviewed_at": common.GetTimestamp(),
	}).Error; err != nil {
		return nil, err
	}
	return request, nil
}

// ApproveInvitationRequest 通过申请并标记关联的邀请码。
func ApproveInvitationRequest(id int, reviewerId int, code *InvitationCode, note string) (*InvitationRequest, error) {
	request, err := GetInvitationRequestById(id)
	if err != nil {
		return nil, err
	}
	if request.Status != InvitationRequestStatusPending {
		return nil, errors.New("this request has already been reviewed")
	}
	if err := DB.Model(request).Updates(map[string]any{
		"status":      InvitationRequestStatusApproved,
		"review_note": strings.TrimSpace(note),
		"reviewed_by": reviewerId,
		"reviewed_at": common.GetTimestamp(),
		"code_id":     code.Id,
		"code":        code.Code,
	}).Error; err != nil {
		return nil, err
	}
	request.Status = InvitationRequestStatusApproved
	request.CodeId = code.Id
	request.Code = code.Code
	return request, nil
}
