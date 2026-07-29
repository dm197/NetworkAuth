package services

import (
	"NetworkAuth/database"
	"NetworkAuth/models"
	"NetworkAuth/utils"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

// ============================================================================
// 账号服务
// ============================================================================
//
// 账号（Member）是应用的最终用户，区别于后台管理员（User）。
// 注册账号与卡密账号统一存储于 members 表，本服务负责后台对其的管理操作。

// MemberProfileUpdate 后台编辑账号的可选字段：nil 表示不修改该项。
type MemberProfileUpdate struct {
	ExpiredAt *time.Time // 到期时间
	Permanent *bool      // true=设为永久，优先于 ExpiredAt
	Remark    *string
}

// UpdateMemberProfile 后台编辑账号资料：按需修改到期/备注，只改提交了的字段。
func UpdateMemberProfile(id uint, up MemberProfileUpdate) (*models.Member, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}
	var member models.Member
	if err := db.First(&member, id).Error; err != nil {
		return nil, errors.New("账号不存在")
	}

	updates := map[string]interface{}{}

	switch {
	case up.Permanent != nil && *up.Permanent:
		updates["expired_at"] = models.PermanentTime
		member.ExpiredAt = models.PermanentTime
	case up.ExpiredAt != nil:
		updates["expired_at"] = *up.ExpiredAt
		member.ExpiredAt = *up.ExpiredAt
	}

	if up.Remark != nil {
		updates["remark"] = *up.Remark
		member.Remark = *up.Remark
	}

	if len(updates) == 0 {
		return &member, nil
	}
	if err := db.Model(&member).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &member, nil
}

// CreateMember 后台创建注册型账号。
// durationMinutes 为初始时长（分钟），models.CardDurationPermanent(-1) 表示永久。
func CreateMember(appUUID, username, password string, durationMinutes int, remark string) (*models.Member, error) {
	return CreateMemberWithAgent(appUUID, username, password, durationMinutes, remark, 0)
}

// CreateMemberWithAgent 创建终端账号，可指定归属代理ID。
func CreateMemberWithAgent(appUUID, username, password string, durationMinutes int, remark string, agentID uint) (*models.Member, error) {
	appUUID = strings.TrimSpace(appUUID)
	username = strings.TrimSpace(username)
	if appUUID == "" || username == "" {
		return nil, errors.New("应用与用户名不能为空")
	}
	if password == "" {
		return nil, errors.New("密码不能为空")
	}

	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}

	// 校验应用存在
	var app models.App
	if err := db.Where("uuid = ?", appUUID).First(&app).Error; err != nil {
		return nil, errors.New("应用不存在")
	}
	_ = app

	// 同应用下用户名唯一
	var dupCount int64
	if err := db.Model(&models.Member{}).Where("app_uuid = ? AND username = ?", appUUID, username).Count(&dupCount).Error; err != nil {
		return nil, err
	}
	if dupCount > 0 {
		return nil, errors.New("该应用下用户名已存在")
	}

	salt, err := utils.GenerateRandomSalt()
	if err != nil {
		return nil, err
	}
	hashed, err := utils.HashPasswordWithSalt(password, salt)
	if err != nil {
		return nil, err
	}

	member := models.Member{
		AppUUID:      appUUID,
		Username:     username,
		Type:         models.MemberTypeRegister,
		Password:     hashed,
		PasswordSalt: salt,
		Status:       models.MemberStatusNormal,
		Remark:       remark,
		AgentID:      agentID,
	}
	member.ExpiredAt = expiryFromDuration(durationMinutes)
	if err := db.Create(&member).Error; err != nil {
		return nil, err
	}
	return &member, nil
}

// expiryFromDuration 由初始时长计算到期时间：永久返回 PermanentTime，否则 now + 时长。
func expiryFromDuration(durationMinutes int) time.Time {
	if durationMinutes == models.CardDurationPermanent {
		return models.PermanentTime
	}
	return time.Now().Add(time.Duration(durationMinutes) * time.Minute)
}

// SetMembersStatus 批量设置账号状态（正常/封停/黑名单）。
func SetMembersStatus(ids []uint, status int) error {
	if len(ids) == 0 {
		return nil
	}
	if status != models.MemberStatusNormal &&
		status != models.MemberStatusDisabled &&
		status != models.MemberStatusBlack {
		return errors.New("无效的状态值")
	}
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	return db.Model(&models.Member{}).Where("id IN ?", ids).Update("status", status).Error
}

// RechargeMemberTime 为账号充值时长（分钟）。
// 已过期的账号从当前时间起算；永久账号保持永久不变。
func RechargeMemberTime(id uint, minutes int) error {
	if minutes <= 0 {
		return errors.New("充值时长必须大于0")
	}
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	var member models.Member
	if err := db.First(&member, id).Error; err != nil {
		return errors.New("账号不存在")
	}
	if member.ExpiredAt.Equal(models.PermanentTime) {
		// 永久账号无需充值
		return nil
	}
	base := member.ExpiredAt
	now := time.Now()
	if base.Before(now) {
		base = now
	}
	newExpiry := base.Add(time.Duration(minutes) * time.Minute)
	return db.Model(&member).Update("expired_at", newExpiry).Error
}

// DeductMemberTime 扣除账号时长（分钟），到期时间不早于当前时间。
// 永久账号不允许直接扣时，需先通过 SetMemberExpiry 重设到期时间。
func DeductMemberTime(id uint, minutes int) error {
	if minutes <= 0 {
		return errors.New("扣除时长必须大于0")
	}
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	var member models.Member
	if err := db.First(&member, id).Error; err != nil {
		return errors.New("账号不存在")
	}
	if member.ExpiredAt.Equal(models.PermanentTime) {
		return errors.New("永久账号无法扣时，请先重设到期时间")
	}
	now := time.Now()
	newExpiry := member.ExpiredAt.Add(-time.Duration(minutes) * time.Minute)
	if newExpiry.Before(now) {
		newExpiry = now
	}
	return db.Model(&member).Update("expired_at", newExpiry).Error
}

// SetMemberExpiry 直接设置账号到期时间（用于修正/设为永久）。
func SetMemberExpiry(id uint, expiredAt time.Time) error {
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	return db.Model(&models.Member{}).Where("id = ?", id).Update("expired_at", expiredAt).Error
}

// BatchRechargeResult 批量加时结果统计。
type BatchRechargeResult struct {
	Total         int `json:"total"`          // 命中目标账号数
	TimeAdded     int `json:"time_added"`     // 已加时账号数
	SkipPermanent int `json:"skip_permanent"` // 加时时跳过的永久账号数
}

// BatchRecharge 批量为账号加时长（维护补偿等场景）。
// all=false 时按 ids 定向；all=true 时全体（appUUID 非空则限定该应用）。
func BatchRecharge(ids []uint, all bool, appUUID string, minutes int) (*BatchRechargeResult, error) {
	if minutes <= 0 {
		return nil, errors.New("请填写要增加的时长")
	}
	if !all && len(ids) == 0 {
		return nil, errors.New("请选择要操作的账号")
	}
	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}

	q := db.Model(&models.Member{})
	if all {
		if appUUID = strings.TrimSpace(appUUID); appUUID != "" {
			q = q.Where("app_uuid = ?", appUUID)
		}
	} else {
		q = q.Where("id IN ?", ids)
	}
	var members []models.Member
	if err := q.Find(&members).Error; err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return &BatchRechargeResult{}, nil
	}

	res := &BatchRechargeResult{Total: len(members)}
	now := time.Now()
	err = db.Transaction(func(tx *gorm.DB) error {
		for i := range members {
			m := &members[i]
			if minutes > 0 {
				if m.ExpiredAt.Equal(models.PermanentTime) {
					res.SkipPermanent++
					continue
				}
				base := m.ExpiredAt
				if base.Before(now) {
					base = now
				}
				newExpiry := base.Add(time.Duration(minutes) * time.Minute)
				if err := tx.Model(m).Update("expired_at", newExpiry).Error; err != nil {
					return err
				}
				res.TimeAdded++
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// BatchRechargeByAgentIDs 批量加时，限定在指定的代理ID集合内。
// all=true 时对 agentIDs 范围内所有账号加时；指定 ids 时按 ids 操作（仍需上层校验归属）。
func BatchRechargeByAgentIDs(ids []uint, all bool, agentIDs []uint, minutes int) (*BatchRechargeResult, error) {
	if minutes <= 0 {
		return nil, errors.New("请填写要增加的时长")
	}
	if !all && len(ids) == 0 {
		return nil, errors.New("请选择要操作的账号")
	}
	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}

	q := db.Model(&models.Member{})
	if all {
		if len(agentIDs) > 0 {
			q = q.Where("agent_id IN ?", agentIDs)
		}
	} else {
		q = q.Where("id IN ?", ids)
	}
	var members []models.Member
	if err := q.Find(&members).Error; err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return &BatchRechargeResult{}, nil
	}

	res := &BatchRechargeResult{Total: len(members)}
	now := time.Now()
	err = db.Transaction(func(tx *gorm.DB) error {
		for i := range members {
			m := &members[i]
			if minutes > 0 {
				if m.ExpiredAt.Equal(models.PermanentTime) {
					res.SkipPermanent++
					continue
				}
				base := m.ExpiredAt
				if base.Before(now) {
					base = now
				}
				newExpiry := base.Add(time.Duration(minutes) * time.Minute)
				if err := tx.Model(m).Update("expired_at", newExpiry).Error; err != nil {
					return err
				}
				res.TimeAdded++
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// ResetMemberPassword 重置账号密码（重新生成盐值）。
func ResetMemberPassword(id uint, newPassword string) error {
	if strings.TrimSpace(newPassword) == "" {
		return errors.New("新密码不能为空")
	}
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	salt, err := utils.GenerateRandomSalt()
	if err != nil {
		return err
	}
	hashed, err := utils.HashPasswordWithSalt(newPassword, salt)
	if err != nil {
		return err
	}
	return db.Model(&models.Member{}).Where("id = ?", id).Updates(map[string]interface{}{
		"password":      hashed,
		"password_salt": salt,
	}).Error
}

// UpdateMemberRemark 更新账号备注。
func UpdateMemberRemark(id uint, remark string) error {
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	return db.Model(&models.Member{}).Where("id = ?", id).Update("remark", remark).Error
}

// ClearMemberBindings 清空某账号的机器码/IP 绑定（后台解绑）。
func ClearMemberBindings(memberUUID string) error {
	memberUUID = strings.TrimSpace(memberUUID)
	if memberUUID == "" {
		return errors.New("账号UUID不能为空")
	}
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	return db.Where("member_uuid = ?", memberUUID).Delete(&models.Binding{}).Error
}

// DeleteMembers 批量删除账号，并级联删除其绑定记录。
func DeleteMembers(ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		// 先取出待删用户的 UUID，用于级联清理绑定
		var uuids []string
		if err := tx.Model(&models.Member{}).Where("id IN ?", ids).Pluck("uuid", &uuids).Error; err != nil {
			return err
		}
		if len(uuids) > 0 {
			if err := tx.Where("member_uuid IN ?", uuids).Delete(&models.Binding{}).Error; err != nil {
				return err
			}
		}
		return tx.Delete(&models.Member{}, ids).Error
	})
}
