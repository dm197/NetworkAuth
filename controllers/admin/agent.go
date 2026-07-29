package admin

import (
	"NetworkAuth/controllers"
	"NetworkAuth/models"
	"NetworkAuth/services"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// ============================================================================
// 管理后台代理管理 API
// ============================================================================

var agentBaseController = controllers.NewBaseController()

// AgentListHandler 代理列表
func AgentListHandler(c *gin.Context) {
	page, limit := agentBaseController.GetPaginationParams(c)
	appUUID := strings.TrimSpace(c.Query("app_uuid"))
	search := strings.TrimSpace(c.Query("search"))

	results, total, err := services.ListAgents(page, limit, 0, appUUID, search)
	if err != nil {
		logrus.WithError(err).Error("Failed to list agents")
		agentBaseController.HandleInternalError(c, "查询代理列表失败", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":  0,
		"msg":   "success",
		"count": total,
		"data":  results,
	})
}

// AgentCreateHandler 开通代理
func AgentCreateHandler(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		AppUUIDs string `json:"app_uuids"`
		Remark   string `json:"remark"`
	}
	if !agentBaseController.BindJSON(c, &req) {
		return
	}
	if !agentBaseController.ValidateRequired(c, map[string]interface{}{
		"代理账号": req.Username,
		"代理密码": req.Password,
	}) {
		return
	}

	agent, err := services.CreateAgent(services.CreateAgentInput{
		ParentID: 0,
		Level:    1,
		Username: req.Username,
		Password: req.Password,
		AppUUIDs: req.AppUUIDs,
		Remark:   req.Remark,
	})
	if err != nil {
		agentBaseController.HandleValidationError(c, err.Error())
		return
	}

	recordMemberLog(c, "开通代理", fmt.Sprintf("开通代理 %s（ID:%d）", agent.Username, agent.ID))
	agentBaseController.HandleSuccess(c, "开通成功", gin.H{"id": agent.ID, "uuid": agent.UUID})
}

// AgentSetStatusHandler 设置代理状态
func AgentSetStatusHandler(c *gin.Context) {
	var req struct {
		ID     uint `json:"id"`
		Status int  `json:"status"`
	}
	if !agentBaseController.BindJSON(c, &req) {
		return
	}
	if err := services.UpdateAgentStatus(req.ID, req.Status); err != nil {
		agentBaseController.HandleValidationError(c, err.Error())
		return
	}
	recordMemberLog(c, "代理状态", fmt.Sprintf("设置代理ID %d 状态为 %d", req.ID, req.Status))
	agentBaseController.HandleSuccess(c, "操作成功", nil)
}

// AgentDeleteHandler 删除代理
func AgentDeleteHandler(c *gin.Context) {
	var req struct {
		ID uint `json:"id"`
	}
	if !agentBaseController.BindJSON(c, &req) {
		return
	}
	if err := services.DeleteAgent(req.ID); err != nil {
		agentBaseController.HandleValidationError(c, err.Error())
		return
	}
	recordMemberLog(c, "删除代理", fmt.Sprintf("删除代理ID %d", req.ID))
	agentBaseController.HandleSuccess(c, "删除成功", nil)
}

// AgentRechargeHandler 代理充值/扣款
func AgentRechargeHandler(c *gin.Context) {
	var req struct {
		ID       uint    `json:"id"`
		Type     int     `json:"type"`
		Amount   float64 `json:"amount"`
		AppUUIDs string  `json:"app_uuids"`
		Remark   string  `json:"remark"`
	}
	if !agentBaseController.BindJSON(c, &req) {
		return
	}
	if req.ID == 0 {
		agentBaseController.HandleValidationError(c, "代理ID不能为空")
		return
	}

	operator := c.GetString("admin_username")
	if operator == "" {
		operator = "admin"
	}

	agent, err := services.AgentRecharge(req.ID, req.Type, req.Amount, req.AppUUIDs, operator, req.Remark)
	if err != nil {
		agentBaseController.HandleValidationError(c, err.Error())
		return
	}

	typeText := "充值"
	if req.Type == models.AgentRechargeTypeDeduct {
		typeText = "扣款"
	}
	recordMemberLog(c, "代理"+typeText, fmt.Sprintf("代理 %s %s %.2f元，余额%.2f", agent.Username, typeText, req.Amount, agent.Balance))
	agentBaseController.HandleSuccess(c, typeText+"成功", gin.H{"balance": agent.Balance})
}

// AgentBalancesHandler 获取代理各应用余额
func AgentBalancesHandler(c *gin.Context) {
	agentIDStr := c.Query("agent_id")
	if agentIDStr == "" {
		agentBaseController.HandleValidationError(c, "代理ID不能为空")
		return
	}
	var agentID uint
	fmt.Sscanf(agentIDStr, "%d", &agentID)

	balances, err := services.GetAgentAppBalances(agentID)
	if err != nil {
		agentBaseController.HandleInternalError(c, "查询余额失败", err)
		return
	}
	agentBaseController.HandleSuccess(c, "success", balances)
}

// AgentCardConfigListHandler 代理卡密配置列表
func AgentCardConfigListHandler(c *gin.Context) {
	agentIDStr := c.Query("agent_id")
	appUUID := c.Query("app_uuid")
	if agentIDStr == "" {
		agentBaseController.HandleValidationError(c, "代理ID不能为空")
		return
	}
	var agentID uint
	fmt.Sscanf(agentIDStr, "%d", &agentID)

	results, err := services.ListAgentCardConfigs(agentID, appUUID)
	if err != nil {
		agentBaseController.HandleInternalError(c, "查询卡密配置失败", err)
		return
	}
	agentBaseController.HandleSuccess(c, "success", results)
}

// AgentCardConfigSaveHandler 保存代理卡密配置
func AgentCardConfigSaveHandler(c *gin.Context) {
	var req struct {
		AgentID uint                    `json:"agent_id"`
		Configs []models.AgentCardConfig `json:"configs"`
	}
	if !agentBaseController.BindJSON(c, &req) {
		return
	}
	if req.AgentID == 0 {
		agentBaseController.HandleValidationError(c, "代理ID不能为空")
		return
	}

	// 管理员直开的代理无上级，parentAgentID=0
	if err := services.SaveAgentCardConfig(req.AgentID, 0, req.Configs); err != nil {
		agentBaseController.HandleValidationError(c, err.Error())
		return
	}
	recordMemberLog(c, "代理卡密配置", fmt.Sprintf("更新代理ID %d 的卡密配置", req.AgentID))
	agentBaseController.HandleSuccess(c, "保存成功", nil)
}

// AgentPermissionListHandler 代理权限列表
func AgentPermissionListHandler(c *gin.Context) {
	agentIDStr := c.Query("agent_id")
	if agentIDStr == "" {
		agentBaseController.HandleValidationError(c, "代理ID不能为空")
		return
	}
	var agentID uint
	fmt.Sscanf(agentIDStr, "%d", &agentID)

	perms, err := services.GetAgentPermissions(agentID)
	if err != nil {
		agentBaseController.HandleInternalError(c, "查询权限失败", err)
		return
	}

	// 合并权限定义和实际状态
	allPerms := models.AllAgentPermissions()
	permMap := make(map[string]bool)
	for _, p := range perms {
		permMap[p.PermissionKey] = p.Enabled
	}
	type PermResult struct {
		Key     string `json:"key"`
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
	}
	results := make([]PermResult, len(allPerms))
	for i, p := range allPerms {
		results[i] = PermResult{Key: p.Key, Name: p.Name, Enabled: permMap[p.Key]}
	}
	agentBaseController.HandleSuccess(c, "success", results)
}

// AgentPermissionSaveHandler 保存代理权限
func AgentPermissionSaveHandler(c *gin.Context) {
	var req struct {
		AgentID uint              `json:"agent_id"`
		Perms   map[string]bool   `json:"perms"`
	}
	if !agentBaseController.BindJSON(c, &req) {
		return
	}
	if req.AgentID == 0 {
		agentBaseController.HandleValidationError(c, "代理ID不能为空")
		return
	}
	if err := services.SaveAgentPermissions(req.AgentID, req.Perms); err != nil {
		agentBaseController.HandleValidationError(c, err.Error())
		return
	}
	recordMemberLog(c, "代理权限", fmt.Sprintf("更新代理ID %d 的权限", req.AgentID))
	agentBaseController.HandleSuccess(c, "保存成功", nil)
}

// AgentCardRecordListHandler 开卡记录列表（管理员视角，查全部）
func AgentCardRecordListHandler(c *gin.Context) {
	page, limit := agentBaseController.GetPaginationParams(c)
	appUUID := strings.TrimSpace(c.Query("app_uuid"))
	agentUUID := strings.TrimSpace(c.Query("agent_uuid"))

	results, total, err := services.ListAgentCardRecords(page, limit, 0, false, appUUID, agentUUID)
	if err != nil {
		agentBaseController.HandleInternalError(c, "查询开卡记录失败", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":  0,
		"msg":   "success",
		"count": total,
		"data":  results,
	})
}

// AgentRechargeRecordListHandler 代理充值记录列表
func AgentRechargeRecordListHandler(c *gin.Context) {
	page, limit := agentBaseController.GetPaginationParams(c)
	agentIDStr := c.Query("agent_id")
	var agentID uint
	if agentIDStr != "" {
		fmt.Sscanf(agentIDStr, "%d", &agentID)
	}

	records, total, err := services.ListAgentRechargeRecords(page, limit, agentID)
	if err != nil {
		agentBaseController.HandleInternalError(c, "查询充值记录失败", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":  0,
		"msg":   "success",
		"count": total,
		"data":  records,
	})
}

// AgentResetPasswordHandler 重置代理密码
func AgentResetPasswordHandler(c *gin.Context) {
	var req struct {
		ID       uint   `json:"id"`
		Password string `json:"password"`
	}
	if !agentBaseController.BindJSON(c, &req) {
		return
	}
	if req.ID == 0 {
		agentBaseController.HandleValidationError(c, "代理ID不能为空")
		return
	}
	if !agentBaseController.ValidateRequired(c, map[string]interface{}{"新密码": req.Password}) {
		return
	}
	if err := services.ResetAgentPassword(req.ID, req.Password); err != nil {
		agentBaseController.HandleValidationError(c, err.Error())
		return
	}
	recordMemberLog(c, "重置代理密码", fmt.Sprintf("重置代理ID %d 的密码", req.ID))
	agentBaseController.HandleSuccess(c, "密码重置成功", nil)
}

// AgentUpdateRemarkHandler 更新代理备注
func AgentUpdateRemarkHandler(c *gin.Context) {
	var req struct {
		ID     uint   `json:"id"`
		Remark string `json:"remark"`
	}
	if !agentBaseController.BindJSON(c, &req) {
		return
	}
	if err := services.UpdateAgentRemark(req.ID, req.Remark); err != nil {
		agentBaseController.HandleValidationError(c, err.Error())
		return
	}
	agentBaseController.HandleSuccess(c, "更新成功", nil)
}

// AgentUpdateAppsHandler 更新代理所属应用
func AgentUpdateAppsHandler(c *gin.Context) {
	var req struct {
		ID       uint   `json:"id"`
		AppUUIDs string `json:"app_uuids"`
	}
	if !agentBaseController.BindJSON(c, &req) {
		return
	}
	if req.ID == 0 {
		agentBaseController.HandleValidationError(c, "代理ID不能为空")
		return
	}
	if err := services.UpdateAgentApps(req.ID, req.AppUUIDs); err != nil {
		agentBaseController.HandleValidationError(c, err.Error())
		return
	}
	recordMemberLog(c, "编辑代理应用", fmt.Sprintf("更新代理ID %d 的所属应用", req.ID))
	agentBaseController.HandleSuccess(c, "更新成功", nil)
}
