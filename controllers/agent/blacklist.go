package agent

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"NetworkAuth/models"
	"NetworkAuth/services"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// ============================================================================
// 拉黑管理：设备(机器码) / IP / 地区 维度封禁（仅当前代理应用范围内）
// ============================================================================

// agentBlacklistTypeText 黑名单类型中文名。
func agentBlacklistTypeText(t int) string {
	switch t {
	case models.BlacklistTypeMachine:
		return "设备"
	case models.BlacklistTypeIP:
		return "IP"
	case models.BlacklistTypeRegion:
		return "地区"
	default:
		return "未知"
	}
}

// AgentBlacklistListHandler 黑名单列表（分页 + app_uuid / type 筛选 + value/username 搜索）。
// 直接在 DB 查询中加 WHERE app_uuid IN (代理的app_uuids) 条件，限制在代理应用范围内。
func AgentBlacklistListHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	page, limit := baseController.GetPaginationParams(c)

	appUUIDs := agentAppUUIDs(agent)
	if len(appUUIDs) == 0 {
		c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "count": 0, "data": []interface{}{}})
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}

	appSet := agentAppUUIDSet(agent)
	appUUID := strings.TrimSpace(c.Query("app_uuid"))
	search := strings.TrimSpace(c.Query("search"))

	// 应用筛选必须是代理范围内的应用，否则返回空
	if appUUID != "" && !appSet[appUUID] {
		c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "count": 0, "data": []interface{}{}})
		return
	}

	query := db.Model(&models.Blacklist{}).Where("app_uuid IN ?", appUUIDs)
	if appUUID != "" {
		query = query.Where("app_uuid = ?", appUUID)
	}
	if ts := strings.TrimSpace(c.Query("type")); ts != "" {
		if t, err := strconv.Atoi(ts); err == nil {
			query = query.Where("type = ?", t)
		}
	}
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("value LIKE ? OR username LIKE ?", like, like)
	}

	items, total, err := services.Paginate[models.Blacklist](query, page, limit, "created_at DESC")
	if err != nil {
		logrus.WithError(err).Error("Failed to fetch agent blacklist")
		baseController.HandleInternalError(c, "查询黑名单失败", err)
		return
	}

	type BlacklistResponse struct {
		ID        uint   `json:"id"`
		AppUUID   string `json:"app_uuid"`
		Type      int    `json:"type"`
		TypeText  string `json:"type_text"`
		Value     string `json:"value"`
		Province  string `json:"province"`
		City      string `json:"city"`
		Username  string `json:"username"`
		Remark    string `json:"remark"`
		CreatedAt string `json:"created_at"`
	}
	list := make([]BlacklistResponse, 0, len(items))
	for _, b := range items {
		list = append(list, BlacklistResponse{
			ID:        b.ID,
			AppUUID:   b.AppUUID,
			Type:      b.Type,
			TypeText:  agentBlacklistTypeText(b.Type),
			Value:     b.Value,
			Province:  b.Province,
			City:      b.City,
			Username:  b.Username,
			Remark:    b.Remark,
			CreatedAt: b.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "count": total, "data": list})
}

// AgentBlacklistAddHandler 手动新增黑名单条目（仅代理应用范围）。
func AgentBlacklistAddHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		AppUUID  string `json:"app_uuid"`
		Type     int    `json:"type"`
		Value    string `json:"value"`
		Province string `json:"province"`
		City     string `json:"city"`
		Remark   string `json:"remark"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if strings.TrimSpace(req.AppUUID) == "" {
		baseController.HandleValidationError(c, "请选择应用")
		return
	}
	// 验证 app_uuid 在代理范围内
	if !agentAppUUIDSet(agent)[strings.TrimSpace(req.AppUUID)] {
		baseController.HandleValidationError(c, "无权操作该应用")
		return
	}

	if err := services.AddBlacklistManual(req.AppUUID, req.Type, req.Value, req.Province, req.City, req.Remark); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	recordAgentLog(c, "新增黑名单", fmt.Sprintf("新增「%s」黑名单", agentBlacklistTypeText(req.Type)))
	baseController.HandleSuccess(c, "已加入黑名单", nil)
}

// AgentBlacklistDeleteHandler 按ID批量移除黑名单（仅代理应用范围内的条目）。
func AgentBlacklistDeleteHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		IDs []uint `json:"ids"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if len(req.IDs) == 0 {
		baseController.HandleValidationError(c, "请选择要移除的条目")
		return
	}

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	appUUIDs := agentAppUUIDs(agent)
	if len(appUUIDs) == 0 {
		baseController.HandleValidationError(c, "无可用应用")
		return
	}

	// 验证这些黑名单条目的 app_uuid 都在代理应用范围内
	var outOfScope int64
	if err := db.Model(&models.Blacklist{}).
		Where("id IN ?", req.IDs).
		Where("app_uuid NOT IN ?", appUUIDs).
		Count(&outOfScope).Error; err != nil {
		baseController.HandleInternalError(c, "校验失败", err)
		return
	}
	if outOfScope > 0 {
		baseController.HandleValidationError(c, "包含无权操作的条目")
		return
	}

	if err := services.RemoveBlacklist(req.IDs); err != nil {
		baseController.HandleInternalError(c, "移除失败", err)
		return
	}
	recordAgentLog(c, "移除黑名单", fmt.Sprintf("移除 %d 条黑名单", len(req.IDs)))
	baseController.HandleSuccess(c, "已移除", nil)
}
