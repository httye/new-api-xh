package model

import (
	"time"

	"github.com/QuantumNous/new-api/common"

	"gorm.io/gorm"
)

const (
	QuotaGrantKindCheckin = "checkin"
	QuotaGrantKindRedeem  = "redeem"
)

// QuotaGrant 记录一笔会过期的赠送额度（签到 / 兑换码）。
// users.quota 仍然是唯一余额；这里只做「这笔钱什么时候到期、已被消耗多少」的记账，
// 到期时把未消耗的部分从余额里扣掉，实现到期清零。
type QuotaGrant struct {
	Id        int    `json:"id"`
	UserId    int    `json:"user_id" gorm:"not null;index"`
	Kind      string `json:"kind" gorm:"type:varchar(16);index"`
	Amount    int    `json:"amount"`
	Consumed  int    `json:"consumed"`
	ExpiredAt int64  `json:"expired_at" gorm:"bigint;index"`
	CreatedAt int64  `json:"created_at" gorm:"bigint;index"`
}

func (QuotaGrant) TableName() string {
	return "quota_grants"
}

// CreateQuotaGrant 记录一笔赠送额度；expireDays <= 0 表示永不过期。
func CreateQuotaGrant(userId int, kind string, amount int, expireDays int, now time.Time) error {
	return CreateQuotaGrantTx(DB, userId, kind, amount, expireDays, now)
}

// CreateQuotaGrantTx 在事务中记录一笔赠送额度。
func CreateQuotaGrantTx(tx *gorm.DB, userId int, kind string, amount int, expireDays int, now time.Time) error {
	if userId <= 0 || amount <= 0 {
		return nil
	}
	grant := &QuotaGrant{
		UserId:    userId,
		Kind:      kind,
		Amount:    amount,
		CreatedAt: now.Unix(),
	}
	if expireDays > 0 {
		grant.ExpiredAt = now.AddDate(0, 0, expireDays).Unix()
	}
	return tx.Create(grant).Error
}

// ConsumeQuotaGrants 把一次消费按「最早到期优先」分摊到各个赠送额度上。
// 只更新记账（consumed），不改变 users.quota，余额扣减仍由调用方完成。
func ConsumeQuotaGrants(userId int, quota int, now time.Time) error {
	if userId <= 0 || quota <= 0 {
		return nil
	}
	return ConsumeQuotaGrantsTx(DB, userId, quota, now)
}

// ConsumeQuotaGrantsTx 是 ConsumeQuotaGrants 的事务版本。
func ConsumeQuotaGrantsTx(tx *gorm.DB, userId int, quota int, now time.Time) error {
	grants := make([]QuotaGrant, 0)
	err := tx.Where("user_id = ? AND consumed < amount AND (expired_at = 0 OR expired_at > ?)", userId, now.Unix()).
		Order("CASE WHEN expired_at = 0 THEN 1 ELSE 0 END, expired_at asc, id asc").
		Find(&grants).Error
	if err != nil {
		return err
	}
	remaining := quota
	for _, grant := range grants {
		if remaining <= 0 {
			break
		}
		left := grant.Amount - grant.Consumed
		if left <= 0 {
			continue
		}
		take := left
		if take > remaining {
			take = remaining
		}
		if err := tx.Model(&QuotaGrant{}).Where("id = ?", grant.Id).
			Update("consumed", gorm.Expr("consumed + ?", take)).Error; err != nil {
			return err
		}
		remaining -= take
	}
	return nil
}

// QuotaGrantSummary 是给前端展示的赠送额度使用情况。
type QuotaGrantSummary struct {
	Kind      string `json:"kind"`
	Amount    int64  `json:"amount"`
	Consumed  int64  `json:"consumed"`
	Remaining int64  `json:"remaining"`
	ExpireAt  int64  `json:"expire_at"`
}

// GetQuotaGrantSummary 汇总用户各类型赠送额度的剩余量与最近到期时间。
func GetQuotaGrantSummary(userId int, now time.Time) ([]QuotaGrantSummary, error) {
	type row struct {
		Kind     string
		Amount   int64
		Consumed int64
		ExpireAt int64
	}
	rows := make([]row, 0)
	err := DB.Model(&QuotaGrant{}).
		Select("kind, SUM(amount) AS amount, SUM(consumed) AS consumed, MIN(CASE WHEN expired_at = 0 THEN 0 ELSE expired_at END) AS expire_at").
		Where("user_id = ?", userId).
		Group("kind").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	summary := make([]QuotaGrantSummary, 0, len(rows))
	for _, item := range rows {
		summary = append(summary, QuotaGrantSummary{
			Kind:      item.Kind,
			Amount:    item.Amount,
			Consumed:  item.Consumed,
			Remaining: max(item.Amount-item.Consumed, 0),
			ExpireAt:  item.ExpireAt,
		})
	}
	return summary, nil
}

// ExpireQuotaGrants 把已到期的赠送额度未使用部分从余额中扣除（到期清零）。
// SQLite 下不做跨语句事务也能保证幂等：先把 consumed 置为 amount，再扣款。
func ExpireQuotaGrants(now time.Time) (int64, int, error) {
	grants := make([]QuotaGrant, 0)
	if err := DB.Where("consumed < amount AND expired_at > 0 AND expired_at <= ?", now.Unix()).
		Order("id asc").Limit(500).Find(&grants).Error; err != nil {
		return 0, 0, err
	}
	if len(grants) == 0 {
		return 0, 0, nil
	}
	var totalExpired int64
	users := 0
	for _, grant := range grants {
		left := grant.Amount - grant.Consumed
		if left <= 0 {
			continue
		}
		// 先占位，避免重复扣除
		result := DB.Model(&QuotaGrant{}).
			Where("id = ? AND consumed = ?", grant.Id, grant.Consumed).
			Update("consumed", grant.Amount)
		if result.Error != nil {
			return totalExpired, users, result.Error
		}
		if result.RowsAffected == 0 {
			continue
		}
		if err := DB.Model(&User{}).Where("id = ? AND quota >= ?", grant.UserId, left).
			Update("quota", gorm.Expr("quota - ?", left)).Error; err != nil {
			return totalExpired, users, err
		}
		_ = DB.Model(&User{}).Where("id = ? AND quota < ?", grant.UserId, left).
			Update("quota", 0).Error
		totalExpired += int64(left)
		users++
	}
	if users > 0 {
		common.SysLog(common.LogText("expired %d quota grants for %d users", totalExpired, users))
	}
	return totalExpired, users, nil
}
