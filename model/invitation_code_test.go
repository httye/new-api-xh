package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func resetInvitationCodes(t *testing.T) {
	t.Helper()
	require.NoError(t, DB.AutoMigrate(&InvitationCode{}))
	require.NoError(t, DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&InvitationCode{}).Error)
	t.Cleanup(func() {
		require.NoError(t, DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&InvitationCode{}).Error)
	})
}

func TestClaimInvitationCodeRejectsUnavailableCodes(t *testing.T) {
	resetInvitationCodes(t)

	now := common.GetTimestamp()
	require.NoError(t, DB.Create(&[]InvitationCode{
		{Code: "ENABLED-CODE", Status: InvitationCodeStatusEnabled, CreatedTime: now},
		{Code: "USED-CODE", Status: InvitationCodeStatusUsed, CreatedTime: now, UsedTime: now, UsedByUserId: 7},
		{Code: "DISABLED-CODE", Status: InvitationCodeStatusDisabled, CreatedTime: now},
		{Code: "EXPIRED-CODE", Status: InvitationCodeStatusEnabled, CreatedTime: now, ExpiredTime: now - 60},
	}).Error)

	claimed, err := ClaimInvitationCode("  enabled-code  ")
	require.NoError(t, err)
	assert.Equal(t, InvitationCodeStatusUsed, claimed.Status)
	assert.NotZero(t, claimed.UsedTime)

	tests := []struct {
		name string
		code string
		want error
	}{
		{name: "already claimed", code: "ENABLED-CODE", want: ErrInvitationCodeUsed},
		{name: "used by another user", code: "USED-CODE", want: ErrInvitationCodeUsed},
		{name: "disabled", code: "DISABLED-CODE", want: ErrInvitationCodeDisabled},
		{name: "expired", code: "EXPIRED-CODE", want: ErrInvitationCodeExpired},
		{name: "unknown", code: "NOT-EXIST", want: ErrInvitationCodeInvalid},
		{name: "empty", code: "   ", want: ErrInvitationCodeInvalid},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := ClaimInvitationCode(test.code)
			assert.ErrorIs(t, err, test.want)
		})
	}
}

func TestInvitationCodeBindingKeepsCodeConsumed(t *testing.T) {
	resetInvitationCodes(t)

	now := common.GetTimestamp()
	require.NoError(t, DB.Create(&InvitationCode{
		Code:        "BIND-CODE",
		Status:      InvitationCodeStatusEnabled,
		CreatedTime: now,
	}).Error)

	_, err := ClaimInvitationCode("BIND-CODE")
	require.NoError(t, err)
	require.NoError(t, BindInvitationCodeToUser("BIND-CODE", 42))
	// A code that already names a user must not be returned to the pool.
	require.NoError(t, ReleaseInvitationCode("BIND-CODE"))

	invitationCode := &InvitationCode{}
	require.NoError(t, DB.Where("code = ?", "BIND-CODE").First(invitationCode).Error)
	assert.Equal(t, InvitationCodeStatusUsed, invitationCode.Status)
	assert.Equal(t, 42, invitationCode.UsedByUserId)

	// A claimed but unbound code is released for retry after a failed registration.
	require.NoError(t, DB.Create(&InvitationCode{
		Code:        "RETRY-CODE",
		Status:      InvitationCodeStatusEnabled,
		CreatedTime: now,
	}).Error)
	_, err = ClaimInvitationCode("RETRY-CODE")
	require.NoError(t, err)
	require.NoError(t, ReleaseInvitationCode("RETRY-CODE"))

	retried := &InvitationCode{}
	require.NoError(t, DB.Where("code = ?", "RETRY-CODE").First(retried).Error)
	assert.Equal(t, InvitationCodeStatusEnabled, retried.Status)
	assert.Zero(t, retried.UsedTime)
}

func TestGenerateInvitationCodesAndSearch(t *testing.T) {
	resetInvitationCodes(t)

	codes, err := GenerateInvitationCodes(3, "campaign-a", common.GetTimestamp()+3600, 1)
	require.NoError(t, err)
	require.Len(t, codes, 3)
	for _, code := range codes {
		assert.Len(t, code, InvitationCodeLength)
		assert.Equal(t, code, normalizeInvitationCode(code))
	}

	all, total, err := SearchInvitationCodes("campaign-a", "", 0, 10)
	require.NoError(t, err)
	assert.EqualValues(t, 3, total)
	assert.Len(t, all, 3)

	available, availableTotal, err := SearchInvitationCodes("", "1", 0, 10)
	require.NoError(t, err)
	assert.EqualValues(t, 3, availableTotal)
	assert.Len(t, available, 3)

	require.NoError(t, DB.Create(&InvitationCode{
		Code:        "EXPIRED-ONLY",
		Status:      InvitationCodeStatusEnabled,
		CreatedTime: common.GetTimestamp(),
		ExpiredTime: common.GetTimestamp() - 60,
	}).Error)

	_, expiredTotal, err := SearchInvitationCodes("", "expired", 0, 10)
	require.NoError(t, err)
	assert.EqualValues(t, 1, expiredTotal)

	_, err = GenerateInvitationCodes(0, "", 0, 1)
	assert.Error(t, err)
	_, err = GenerateInvitationCodes(InvitationCodeMaxBatchSize+1, "", 0, 1)
	assert.Error(t, err)
	_, err = GenerateInvitationCodes(1, "", common.GetTimestamp()-10, 1)
	assert.Error(t, err)
}

func TestUpdateAndDeleteInvitationCodes(t *testing.T) {
	resetInvitationCodes(t)

	now := common.GetTimestamp()
	require.NoError(t, DB.Create(&[]InvitationCode{
		{Code: "PLAIN-CODE", Status: InvitationCodeStatusEnabled, CreatedTime: now},
		{Code: "SPENT-CODE", Status: InvitationCodeStatusUsed, CreatedTime: now, UsedTime: now, UsedByUserId: 9},
	}).Error)

	plain := &InvitationCode{}
	require.NoError(t, DB.Where("code = ?", "PLAIN-CODE").First(plain).Error)
	spent := &InvitationCode{}
	require.NoError(t, DB.Where("code = ?", "SPENT-CODE").First(spent).Error)

	disabled := InvitationCodeStatusDisabled
	note := "kept for later"
	require.NoError(t, UpdateInvitationCode(plain.Id, &disabled, &note, nil))
	updated := &InvitationCode{}
	require.NoError(t, DB.Where("id = ?", plain.Id).First(updated).Error)
	assert.Equal(t, InvitationCodeStatusDisabled, updated.Status)
	assert.Equal(t, "kept for later", updated.Note)

	enabled := InvitationCodeStatusEnabled
	assert.ErrorIs(t, UpdateInvitationCode(spent.Id, &enabled, nil, nil), ErrInvitationCodeUsed)

	deleted, err := BatchDeleteInvitationCodes([]int{plain.Id, spent.Id})
	require.NoError(t, err)
	assert.EqualValues(t, 2, deleted)
	_, err = GetInvitationCodeById(plain.Id)
	assert.Error(t, err)
}
