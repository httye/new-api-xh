package controller

import (
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
)

// GetQuotaGrants 返回当前用户各类赠送额度的使用情况与到期时间。
func GetQuotaGrants(c *gin.Context) {
	userId := c.GetInt("id")
	if userId <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	summary, err := model.GetQuotaGrantSummary(userId, time.Now())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	grants := make([]model.QuotaGrant, 0)
	err = model.DB.Where("user_id = ? AND consumed < amount", userId).
		Order("expired_at asc, id asc").Limit(50).Find(&grants).Error
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{
		"summary":             summary,
		"grants":              grants,
		"checkin_expire_days": common.CheckinQuotaExpireDays,
		"redeem_expire_days":  common.RedeemQuotaExpireDays,
	})
}
