package agent

import (
	"NetworkAuth/models"
	"NetworkAuth/services"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// ============================================================================
// 辅助函数：所有数据访问必须限制在代理的 app_uuids 范围内
// ============================================================================

// agentAppUUIDSet 解析当前代理的 app_uuids（逗号分隔字符串）为 set。
func agentAppUUIDSet(agent *models.Agent) map[string]bool {
	set := make(map[string]bool)
	for _, u := range strings.Split(agent.AppUUIDs, ",") {
		u = strings.TrimSpace(u)
		if u != "" {
			set[u] = true
		}
	}
	return set
}

// agentAppUUIDs 解析当前代理的 app_uuids 为切片（用于 IN 查询）。
func agentAppUUIDs(agent *models.Agent) []string {
	set := agentAppUUIDSet(agent)
	list := make([]string, 0, len(set))
	for u := range set {
		list = append(list, u)
	}
	return list
}

// validateMemberBelongsToAgent 验证账号（按ID）属于代理或其下级代理。
func validateMemberBelongsToAgent(db *gorm.DB, memberID uint, agent *models.Agent) bool {
	var member models.Member
	if err := db.Select("agent_id").First(&member, memberID).Error; err != nil {
		return false
	}
	return isMemberOwnedByAgent(member.AgentID, agent, db)
}

// validateMemberUUIDBelongsToAgent 按 UUID 验证账号属于代理或其下级代理。
func validateMemberUUIDBelongsToAgent(db *gorm.DB, memberUUID string, agent *models.Agent) bool {
	var member models.Member
	if err := db.Select("agent_id").Where("uuid = ?", memberUUID).First(&member).Error; err != nil {
		return false
	}
	return isMemberOwnedByAgent(member.AgentID, agent, db)
}

// validateMembersBelongToAgent 批量验证：所有 ID 的账号都必须属于代理或其下级代理。
// ID 列表为空时返回 false。
func validateMembersBelongToAgent(db *gorm.DB, ids []uint, agent *models.Agent) bool {
	if len(ids) == 0 {
		return false
	}
	agentIDs := agentAndSubAgentIDs(agent, db)
	if len(agentIDs) == 0 {
		return false
	}
	var outOfScope int64
	if err := db.Model(&models.Member{}).
		Where("id IN ?", ids).
		Where("agent_id NOT IN ?", agentIDs).
		Count(&outOfScope).Error; err != nil {
		return false
	}
	return outOfScope == 0
}

// isMemberOwnedByAgent 判断 memberAgentID 是否属于当前代理或其下级。
func isMemberOwnedByAgent(memberAgentID uint, agent *models.Agent, db *gorm.DB) bool {
	if memberAgentID == agent.ID {
		return true
	}
	// 检查是否是下级代理
	agentIDs := agentAndSubAgentIDs(agent, db)
	for _, id := range agentIDs {
		if id == memberAgentID {
			return true
		}
	}
	return false
}

// agentAndSubAgentIDs 返回当前代理ID + 所有下级代理ID（递归）。
func agentAndSubAgentIDs(agent *models.Agent, db *gorm.DB) []uint {
	ids := []uint{agent.ID}
	services.CollectSubAgentIDs(db, agent.ID, &ids)
	return ids
}

func agentMemberTypeText(t int) string {
	switch t {
	case models.MemberTypeRegister:
		return "注册账号"
	case models.MemberTypeCard:
		return "卡密账号"
	default:
		return "未知"
	}
}

func agentMemberStatusText(status int) string {
	switch status {
	case models.MemberStatusDisabled:
		return "已封停"
	case models.MemberStatusNormal:
		return "正常"
	case models.MemberStatusBlack:
		return "黑名单"
	default:
		return "未知"
	}
}

// recordAgentLog 记录代理后台操作日志，operator 取当前代理身份。
func recordAgentLog(c *gin.Context, action, details string) {
	operator := c.GetString("agent_username")
	if operator == "" {
		operator = "unknown"
	}
	services.RecordOperationLog(action, operator, c.GetString("agent_uuid"), details)
}

// ============================================================================
// 终端账号管理
// ============================================================================

// AgentMemberListHandler 终端账号列表（仅当前代理及下级代理的账号）。
func AgentMemberListHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	page, limit := baseController.GetPaginationParams(c)

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}

	agentIDs := agentAndSubAgentIDs(agent, db)
	if len(agentIDs) == 0 {
		c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "count": 0, "data": []interface{}{}})
		return
	}

	appSet := agentAppUUIDSet(agent)
	query := db.Model(&models.Member{}).Where("agent_id IN ?", agentIDs)

	if appUUID := strings.TrimSpace(c.Query("app_uuid")); appUUID != "" {
		// 应用筛选必须是代理范围内的应用，否则返回空
		if !appSet[appUUID] {
			c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "count": 0, "data": []interface{}{}})
			return
		}
		query = query.Where("app_uuid = ?", appUUID)
	}
	if typeStr := strings.TrimSpace(c.Query("type")); typeStr != "" {
		if t, err := strconv.Atoi(typeStr); err == nil {
			query = query.Where("type = ?", t)
		}
	}
	if statusStr := strings.TrimSpace(c.Query("status")); statusStr != "" {
		if status, err := strconv.Atoi(statusStr); err == nil {
			query = query.Where("status = ?", status)
		}
	}
	if search := strings.TrimSpace(c.Query("search")); search != "" {
		query = query.Where("username = ?", search)
	}

	members, total, err := services.Paginate[models.Member](query, page, limit, "created_at DESC")
	if err != nil {
		logrus.WithError(err).Error("Failed to fetch agent members")
		baseController.HandleInternalError(c, "查询账号列表失败", err)
		return
	}

	type MemberResponse struct {
		ID                uint   `json:"id"`
		UUID              string `json:"uuid"`
		AppUUID           string `json:"app_uuid"`
		Username          string `json:"username"`
		Type              int    `json:"type"`
		TypeText          string `json:"type_text"`
		Status            int    `json:"status"`
		StatusText        string `json:"status_text"`
		ExpiredAt         string `json:"expired_at"`
		Email             string `json:"email"`
		CardUUID          string `json:"card_uuid"`
		RegisterIP        string `json:"register_ip"`
		MachineRebindUsed int    `json:"machine_rebind_used"`
		IPRebindUsed      int    `json:"ip_rebind_used"`
		TrialUsed         int    `json:"trial_used"`
		TrialDate         string `json:"trial_date"`
		LastLoginAt       string `json:"last_login_at"`
		LastLoginIP       string `json:"last_login_ip"`
		Remark            string `json:"remark"`
		CreatedAt         string `json:"created_at"`
	}

	responseData := make([]MemberResponse, 0, len(members))
	for _, m := range members {
		expiredAt := "永久"
		if !m.ExpiredAt.Equal(models.PermanentTime) {
			expiredAt = m.ExpiredAt.Format("2006-01-02 15:04:05")
		}
		lastLogin := ""
		if m.LastLoginAt != nil {
			lastLogin = m.LastLoginAt.Format("2006-01-02 15:04:05")
		}
		responseData = append(responseData, MemberResponse{
			ID:                m.ID,
			UUID:              m.UUID,
			AppUUID:           m.AppUUID,
			Username:          m.Username,
			Type:              m.Type,
			TypeText:          agentMemberTypeText(m.Type),
			Status:            m.Status,
			StatusText:        agentMemberStatusText(m.Status),
			ExpiredAt:         expiredAt,
			Email:             m.Email,
			CardUUID:          m.CardUUID,
			RegisterIP:        m.RegisterIP,
			MachineRebindUsed: m.MachineRebindUsed,
			IPRebindUsed:      m.IPRebindUsed,
			TrialUsed:         m.TrialUsed,
			TrialDate:         m.TrialDate,
			LastLoginAt:       lastLogin,
			LastLoginIP:       m.LastLoginIP,
			Remark:            m.Remark,
			CreatedAt:         m.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code":  0,
		"msg":   "success",
		"count": total,
		"data":  responseData,
	})
}

// AgentMemberSetStatusHandler 批量设置账号状态（仅代理应用范围内）。
func AgentMemberSetStatusHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		IDs    []uint `json:"ids"`
		Status int    `json:"status"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if len(req.IDs) == 0 {
		baseController.HandleValidationError(c, "请选择要操作的用户")
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	if !validateMembersBelongToAgent(db, req.IDs, agent) {
		baseController.HandleValidationError(c, "包含无权操作的账号")
		return
	}

	if err := services.SetMembersStatus(req.IDs, req.Status); err != nil {
		logrus.WithError(err).Error("Failed to set members status")
		baseController.HandleValidationError(c, err.Error())
		return
	}

	recordAgentLog(c, "设置用户状态", fmt.Sprintf("将 %d 个用户状态设为「%s」", len(req.IDs), agentMemberStatusText(req.Status)))
	baseController.HandleSuccess(c, "操作成功", nil)
}

// AgentMemberRechargeHandler 账号充值（加时长/永久）。
func AgentMemberRechargeHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		ID            uint   `json:"id"`
		DurationValue int    `json:"duration_value"`
		DurationUnit  string `json:"duration_unit"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if req.ID == 0 {
		baseController.HandleValidationError(c, "用户ID不能为空")
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	if !validateMemberBelongsToAgent(db, req.ID, agent) {
		baseController.HandleValidationError(c, "无权操作该账号")
		return
	}

	if req.DurationUnit == "permanent" {
		if err := services.SetMemberExpiry(req.ID, models.PermanentTime); err != nil {
			baseController.HandleInternalError(c, "设置永久失败", err)
			return
		}
		recordAgentLog(c, "用户充值", fmt.Sprintf("将用户ID %d 设为永久", req.ID))
		baseController.HandleSuccess(c, "已设为永久", nil)
		return
	}

	minutes, err := services.CardDurationToMinutes(req.DurationValue, req.DurationUnit)
	if err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	if err := services.RechargeMemberTime(req.ID, minutes); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}

	recordAgentLog(c, "用户充值", fmt.Sprintf("为用户ID %d 充值 %d 分钟", req.ID, minutes))
	baseController.HandleSuccess(c, "充值成功", nil)
}

// AgentMemberDeductHandler 账号扣减时长。
func AgentMemberDeductHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		ID            uint   `json:"id"`
		DurationValue int    `json:"duration_value"`
		DurationUnit  string `json:"duration_unit"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if req.ID == 0 {
		baseController.HandleValidationError(c, "用户ID不能为空")
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	if !validateMemberBelongsToAgent(db, req.ID, agent) {
		baseController.HandleValidationError(c, "无权操作该账号")
		return
	}

	minutes, err := services.CardDurationToMinutes(req.DurationValue, req.DurationUnit)
	if err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	if err := services.DeductMemberTime(req.ID, minutes); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}

	recordAgentLog(c, "用户扣时", fmt.Sprintf("为用户ID %d 扣除 %d 分钟", req.ID, minutes))
	baseController.HandleSuccess(c, "扣时成功", nil)
}

// AgentMemberResetPasswordHandler 重置账号密码。
func AgentMemberResetPasswordHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		ID       uint   `json:"id"`
		Password string `json:"password"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if req.ID == 0 {
		baseController.HandleValidationError(c, "用户ID不能为空")
		return
	}
	if !baseController.ValidateRequired(c, map[string]interface{}{"新密码": req.Password}) {
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	if !validateMemberBelongsToAgent(db, req.ID, agent) {
		baseController.HandleValidationError(c, "无权操作该账号")
		return
	}

	if err := services.ResetMemberPassword(req.ID, req.Password); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}

	recordAgentLog(c, "重置用户密码", fmt.Sprintf("重置了用户ID %d 的密码", req.ID))
	baseController.HandleSuccess(c, "密码重置成功", nil)
}

// AgentMemberUpdateRemarkHandler 更新账号备注。
func AgentMemberUpdateRemarkHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		ID     uint   `json:"id"`
		Remark string `json:"remark"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if req.ID == 0 {
		baseController.HandleValidationError(c, "用户ID不能为空")
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	if !validateMemberBelongsToAgent(db, req.ID, agent) {
		baseController.HandleValidationError(c, "无权操作该账号")
		return
	}

	if err := services.UpdateMemberRemark(req.ID, strings.TrimSpace(req.Remark)); err != nil {
		baseController.HandleInternalError(c, "更新备注失败", err)
		return
	}
	baseController.HandleSuccess(c, "更新成功", nil)
}

// AgentMemberClearBindingsHandler 清空账号绑定（后台解绑）。
func AgentMemberClearBindingsHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		UUID string `json:"uuid"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !baseController.ValidateRequired(c, map[string]interface{}{"账号UUID": req.UUID}) {
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	if !validateMemberUUIDBelongsToAgent(db, req.UUID, agent) {
		baseController.HandleValidationError(c, "无权操作该账号")
		return
	}

	if err := services.ClearMemberBindings(req.UUID); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}

	recordAgentLog(c, "清空用户绑定", fmt.Sprintf("清空了用户 %s 的机器码/IP绑定", req.UUID))
	baseController.HandleSuccess(c, "解绑成功", nil)
}

// AgentMemberKickSessionHandler 踢下线：删除指定会话（id）或某账号全部会话（member_uuid）。
// 验证目标会话/账号归属代理或下级代理，并广播 WS 通知后台在线管理页面刷新。
func AgentMemberKickSessionHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		ID         uint   `json:"id"`
		MemberUUID string `json:"member_uuid"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}

	q := db.Model(&models.MemberSession{})
	if req.ID > 0 {
		// 验证该会话归属代理或下级（通过 member 关联）
		var sess models.MemberSession
		if err := db.Select("member_uuid, app_uuid").First(&sess, req.ID).Error; err != nil {
			baseController.HandleValidationError(c, "会话不存在")
			return
		}
		if sess.MemberUUID != "" {
			if !validateMemberUUIDBelongsToAgent(db, sess.MemberUUID, agent) {
				baseController.HandleValidationError(c, "无权操作该会话")
				return
			}
		} else {
			// 无 member 关联的会话，按 app_uuid 范围验证
			appSet := agentAppUUIDSet(agent)
			if !appSet[sess.AppUUID] {
				baseController.HandleValidationError(c, "无权操作该会话")
				return
			}
		}
		q = q.Where("id = ?", req.ID)
	} else if uuid := strings.TrimSpace(req.MemberUUID); uuid != "" {
		// 验证该账号归属代理或下级
		if !validateMemberUUIDBelongsToAgent(db, uuid, agent) {
			baseController.HandleValidationError(c, "无权操作该账号")
			return
		}
		q = q.Where("member_uuid = ?", uuid)
	} else {
		baseController.HandleValidationError(c, "请指定会话ID或用户UUID")
		return
	}

	res := q.Delete(&models.MemberSession{})
	if res.Error != nil {
		baseController.HandleInternalError(c, "踢下线失败", res.Error)
		return
	}

	// 广播会话变更通知：会话被踢下线，通知后台在线管理页面实时刷新
	if res.RowsAffected > 0 {
		services.GetWSHub().Broadcast([]byte(`{"type":"session_kick"}`))
	}

	recordAgentLog(c, "踢下线", fmt.Sprintf("下线了 %d 个会话", res.RowsAffected))
	baseController.HandleSuccess(c, "操作成功", gin.H{"count": res.RowsAffected})
}

// ============================================================================
// 终端账号管理（补充：与管理员后台对齐，所有操作限制在代理 app_uuids 范围内）
// ============================================================================

// AgentMemberCreateHandler 创建终端账号（注册型）。
// 仅允许在代理应用范围内创建：app_uuid 必须属于当前代理。
func AgentMemberCreateHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		AppUUID       string `json:"app_uuid"`
		Username      string `json:"username"`
		Password      string `json:"password"`
		DurationValue int    `json:"duration_value"`
		DurationUnit  string `json:"duration_unit"`
		Remark        string `json:"remark"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !baseController.ValidateRequired(c, map[string]interface{}{
		"应用UUID": req.AppUUID,
		"用户名":    req.Username,
		"密码":     req.Password,
	}) {
		return
	}

	// 验证 app_uuid 在代理应用范围内
	if !agentAppUUIDSet(agent)[strings.TrimSpace(req.AppUUID)] {
		baseController.HandleValidationError(c, "无权操作该应用")
		return
	}

	// 时长换算初始时长
	durationMinutes := 0
	if req.DurationUnit != "" {
		var err error
		durationMinutes, err = services.CardDurationToMinutes(req.DurationValue, req.DurationUnit)
		if err != nil {
			baseController.HandleValidationError(c, err.Error())
			return
		}
	}

	member, err := services.CreateMemberWithAgent(req.AppUUID, req.Username, req.Password, durationMinutes, strings.TrimSpace(req.Remark), agent.ID)
	if err != nil {
		logrus.WithError(err).Error("Failed to create member")
		baseController.HandleValidationError(c, err.Error())
		return
	}

	recordAgentLog(c, "创建账号", fmt.Sprintf("为应用 %s 创建用户 %s", req.AppUUID, member.Username))
	baseController.HandleSuccess(c, "创建成功", gin.H{"id": member.ID, "uuid": member.UUID})
}

// AgentMemberBindingsHandler 查询账号的机器码/IP绑定列表。
// query 参数: member_uuid。验证账号属于代理应用范围。
// IP绑定若省市为空，用 services.ResolveIPRegion 实时补全。
func AgentMemberBindingsHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	memberUUID := strings.TrimSpace(c.Query("member_uuid"))
	if memberUUID == "" {
		baseController.HandleValidationError(c, "账号UUID不能为空")
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	if !validateMemberUUIDBelongsToAgent(db, memberUUID, agent) {
		baseController.HandleValidationError(c, "无权操作该账号")
		return
	}

	var bindings []models.Binding
	if err := db.Where("member_uuid = ?", memberUUID).Order("created_at DESC").Find(&bindings).Error; err != nil {
		baseController.HandleInternalError(c, "查询绑定列表失败", err)
		return
	}

	type BindingResponse struct {
		Type       int    `json:"type"`
		Value      string `json:"value"`
		DeviceName string `json:"device_name"`
		Province   string `json:"province"`
		City       string `json:"city"`
		CreatedAt  string `json:"created_at"`
	}
	list := make([]BindingResponse, 0, len(bindings))
	for _, b := range bindings {
		province, city := b.Province, b.City
		// IP绑定：库里省市为空（老数据/绑定时未解析）则按当前IP实时补全
		if b.Type == models.BindingTypeIP && province == "" && city == "" {
			province, city = services.ResolveIPRegion(b.Value)
		}
		list = append(list, BindingResponse{
			Type:       b.Type,
			Value:      b.Value,
			DeviceName: b.DeviceName,
			Province:   province,
			City:       city,
			CreatedAt:  b.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": list,
	})
}

// AgentMemberBlacklistHandler 拉黑账号：账号置黑 + 清会话，并按所选维度把其设备/IP/地区加入黑名单。
// 验证账号属于代理应用范围，并广播 WS 通知后台在线管理页面刷新。
func AgentMemberBlacklistHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		ID              uint `json:"id"`
		BlacklistDevice bool `json:"blacklist_device"`
		BlacklistIP     bool `json:"blacklist_ip"`
		BlacklistRegion bool `json:"blacklist_region"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if req.ID == 0 {
		baseController.HandleValidationError(c, "账号ID不能为空")
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	if !validateMemberBelongsToAgent(db, req.ID, agent) {
		baseController.HandleValidationError(c, "无权操作该账号")
		return
	}

	res, err := services.BlacklistMemberFull(req.ID, services.BlacklistOptions{
		Device: req.BlacklistDevice,
		IP:     req.BlacklistIP,
		Region: req.BlacklistRegion,
	})
	if err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}

	recordAgentLog(c, "拉黑账号", fmt.Sprintf(
		"拉黑账号 %v（设备+%v / IP+%v / 地区+%v）",
		res["username"], res["device"], res["ip"], res["region"],
	))

	// 广播会话变更通知：拉黑会清空该账号会话，通知后台在线管理页面实时刷新
	services.GetWSHub().Broadcast([]byte(`{"type":"session_blacklist"}`))

	baseController.HandleSuccess(c, "已拉黑", res)
}

// AgentMemberBatchRechargeHandler 批量加时（维护补偿等）：定向(ids)或全体(all，可限定应用)。
// all=true 时仅作用于代理应用范围内的账号；指定 ids 时所有 id 必须属于代理应用范围；
// 指定 app_uuid 时必须属于代理范围。代理不支持 permanent。
func AgentMemberBatchRechargeHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		IDs           []uint `json:"ids"`
		All           bool   `json:"all"`
		AppUUID       string `json:"app_uuid"`
		DurationValue int    `json:"duration_value"`
		DurationUnit  string `json:"duration_unit"`
		Remark        string `json:"remark"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}

	// 代理批量操作不支持设为永久
	if req.DurationUnit == "permanent" {
		baseController.HandleValidationError(c, "批量操作不支持设为永久")
		return
	}

	// 时长换算成分钟
	minutes := 0
	if req.DurationValue > 0 && strings.TrimSpace(req.DurationUnit) != "" {
		m, err := services.CardDurationToMinutes(req.DurationValue, req.DurationUnit)
		if err != nil {
			baseController.HandleValidationError(c, err.Error())
			return
		}
		minutes = m
	}

	appSet := agentAppUUIDSet(agent)
	if len(appSet) == 0 {
		baseController.HandleValidationError(c, "无可用应用")
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	agentIDs := agentAndSubAgentIDs(agent, db)

	var res *services.BatchRechargeResult
	scope := "选中账号"

	if req.All {
		scope = "全体账号"
		if appUUID := strings.TrimSpace(req.AppUUID); appUUID != "" {
			// 限定单个应用：必须属于代理范围
			if !appSet[appUUID] {
				baseController.HandleValidationError(c, "无权操作该应用")
				return
			}
		}
		// 全体加时：在代理归属范围内操作
		r, err := services.BatchRechargeByAgentIDs(nil, true, agentIDs, minutes)
		if err != nil {
			baseController.HandleValidationError(c, err.Error())
			return
		}
		res = r
	} else {
		// 定向加时：所有 id 必须属于代理及下级
		if len(req.IDs) == 0 {
			baseController.HandleValidationError(c, "请选择要操作的账号")
			return
		}
		if !validateMembersBelongToAgent(db, req.IDs, agent) {
			baseController.HandleValidationError(c, "包含无权操作的账号")
			return
		}
		r, err := services.BatchRechargeByAgentIDs(req.IDs, false, agentIDs, minutes)
		if err != nil {
			baseController.HandleValidationError(c, err.Error())
			return
		}
		res = r
	}

	logMsg := fmt.Sprintf(
		"%s 批量补偿：命中%d（加时%d/永久跳过%d，时长%d分钟）",
		scope, res.Total, res.TimeAdded, res.SkipPermanent, minutes,
	)
	if remark := strings.TrimSpace(req.Remark); remark != "" {
		logMsg += "，备注：" + remark
	}
	recordAgentLog(c, "批量加时", logMsg)
	baseController.HandleSuccess(c, "操作完成", res)
}

// AgentMembersBatchDeleteHandler 批量删除账号。
// 验证所有 id 属于代理应用范围。
func AgentMembersBatchDeleteHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		IDs []uint `json:"ids"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if len(req.IDs) == 0 {
		baseController.HandleValidationError(c, "请选择要删除的用户")
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	if !validateMembersBelongToAgent(db, req.IDs, agent) {
		baseController.HandleValidationError(c, "包含无权操作的账号")
		return
	}

	if err := services.DeleteMembers(req.IDs); err != nil {
		logrus.WithError(err).Error("Failed to batch delete members")
		baseController.HandleInternalError(c, "批量删除失败", err)
		return
	}

	recordAgentLog(c, "删除账号", fmt.Sprintf("批量删除了 %d 个账号", len(req.IDs)))
	baseController.HandleSuccess(c, "批量删除成功", nil)
}
