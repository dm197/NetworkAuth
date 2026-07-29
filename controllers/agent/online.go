package agent

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"NetworkAuth/models"
	"NetworkAuth/services"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// ============================================================================
// 在线管理：跨账号列出当前代理应用范围内的所有在线会话
// ============================================================================
//
// 「在线」= member_sessions 表中现存的会话行（后台 sweep 会周期清理超时会话，
// 与仪表盘 online_sessions 统计口径一致）。仅展示当前代理应用范围内的会话，
// 支持按应用筛选、按用户名/IP/机器码 搜索、分页。

// AgentOnlineSessionsHandler 列出在线会话（分页 + app_uuid 筛选 + username/ip/机器码 搜索）。
// 关联 members 取用户名，登录 IP 实时解析归属地。
func AgentOnlineSessionsHandler(c *gin.Context) {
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
	appUUID := strings.TrimSpace(c.Query("app_uuid"))
	search := strings.TrimSpace(c.Query("search"))

	// 应用筛选必须是代理范围内的应用，否则返回空
	if appUUID != "" && !appSet[appUUID] {
		c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "count": 0, "data": []interface{}{}})
		return
	}

	// 统一的表关联与筛选条件；通过 member 关联代理归属过滤
	applyScope := func(q *gorm.DB) *gorm.DB {
		q = q.Table(models.MemberSession{}.TableName() + " AS s").
			Joins("LEFT JOIN " + models.Member{}.TableName() + " AS m ON m.uuid = s.member_uuid").
			Where("m.agent_id IN ?", agentIDs)
		if appUUID != "" {
			q = q.Where("s.app_uuid = ?", appUUID)
		}
		if search != "" {
			like := "%" + search + "%"
			q = q.Where("m.username LIKE ? OR s.ip LIKE ? OR s.machine_code LIKE ?", like, like, like)
		}
		return q
	}

	var total int64
	if err := applyScope(db).Count(&total).Error; err != nil {
		logrus.WithError(err).Error("Failed to count agent online sessions")
		baseController.HandleInternalError(c, "查询在线会话失败", err)
		return
	}

	// 会话与用户名合并后的行结构（供扫描）
	type sessionRow struct {
		ID           uint
		MemberUUID   string
		AppUUID      string
		MachineCode  string
		IP           string
		Version      string
		DeviceName   string
		LastActiveAt time.Time
		CreatedAt    time.Time
		Username     string
	}

	offset := (page - 1) * limit
	var rows []sessionRow
	if err := applyScope(db).
		Select("s.id, s.member_uuid, s.app_uuid, s.machine_code, s.ip, s.version, s.device_name, s.last_active_at, s.created_at, m.username").
		Order("s.last_active_at DESC").
		Offset(offset).Limit(limit).
		Scan(&rows).Error; err != nil {
		logrus.WithError(err).Error("Failed to fetch agent online sessions")
		baseController.HandleInternalError(c, "查询在线会话失败", err)
		return
	}

	type OnlineResponse struct {
		ID           uint   `json:"id"`
		MemberUUID   string `json:"member_uuid"`
		AppUUID      string `json:"app_uuid"`
		Username     string `json:"username"`
		MachineCode  string `json:"machine_code"`
		IP           string `json:"ip"`
		Version      string `json:"version"`
		DeviceName   string `json:"device_name"`
		Province     string `json:"province"`
		City         string `json:"city"`
		LastActiveAt string `json:"last_active_at"`
		CreatedAt    string `json:"created_at"`
	}
	list := make([]OnlineResponse, 0, len(rows))
	for _, r := range rows {
		province, city := services.ResolveIPRegion(r.IP)
		list = append(list, OnlineResponse{
			ID:           r.ID,
			MemberUUID:   r.MemberUUID,
			AppUUID:      r.AppUUID,
			Username:     r.Username,
			MachineCode:  r.MachineCode,
			IP:           r.IP,
			Version:      r.Version,
			DeviceName:   r.DeviceName,
			Province:     province,
			City:         city,
			LastActiveAt: r.LastActiveAt.Format("2006-01-02 15:04:05"),
			CreatedAt:    r.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code":  0,
		"msg":   "success",
		"count": total,
		"data":  list,
	})
}

// AgentSessionBlacklistHandler 从在线会话拉黑：按会话具体值封禁 设备/IP/地区（可连带拉黑账号），
// 并踢掉命中的在线会话。仅允许操作代理及下级代理归属的账号。
func AgentSessionBlacklistHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		AppUUID          string `json:"app_uuid"`
		MemberUUID       string `json:"member_uuid"`
		Username         string `json:"username"`
		MachineCode      string `json:"machine_code"`
		IP               string `json:"ip"`
		Province         string `json:"province"`
		City             string `json:"city"`
		BlacklistDevice  bool   `json:"blacklist_device"`
		BlacklistIP      bool   `json:"blacklist_ip"`
		BlacklistRegion  bool   `json:"blacklist_region"`
		BlacklistAccount bool   `json:"blacklist_account"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !req.BlacklistDevice && !req.BlacklistIP && !req.BlacklistRegion && !req.BlacklistAccount {
		baseController.HandleValidationError(c, "请至少选择一个拉黑维度")
		return
	}

	// 验证 app_uuid 在代理范围内
	if !agentAppUUIDSet(agent)[strings.TrimSpace(req.AppUUID)] {
		baseController.HandleValidationError(c, "无权操作该应用")
		return
	}

	// 验证账号归属代理或下级
	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}
	if req.MemberUUID != "" {
		if !validateMemberUUIDBelongsToAgent(db, req.MemberUUID, agent) {
			baseController.HandleValidationError(c, "无权操作该账号")
			return
		}
	}

	res, err := services.BlacklistFromSession(
		req.AppUUID, req.MemberUUID, req.Username, req.MachineCode, req.IP, req.Province, req.City,
		services.SessionBlacklistOptions{
			Device:  req.BlacklistDevice,
			IP:      req.BlacklistIP,
			Region:  req.BlacklistRegion,
			Account: req.BlacklistAccount,
		},
	)
	if err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}

	recordAgentLog(c, "拉黑", fmt.Sprintf(
		"在线会话拉黑 %s（设备+%v/IP+%v/地区+%v/账号%v，踢下线%v）",
		req.Username, res["device"], res["ip"], res["region"], res["account"], res["kicked"],
	))

	// 广播会话变更通知：拉黑可能踢下线相关会话，通知后台在线管理页面实时刷新
	services.GetWSHub().Broadcast([]byte(`{"type":"session_blacklist"}`))

	baseController.HandleSuccess(c, "已拉黑", res)
}
