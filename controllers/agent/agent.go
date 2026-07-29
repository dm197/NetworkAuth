package agent

import (
	"NetworkAuth/controllers"
	adminctl "NetworkAuth/controllers/admin"
	"NetworkAuth/models"
	"NetworkAuth/services"
	"NetworkAuth/utils"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

// ============================================================================
// 代理后台认证
// ============================================================================

// AgentJWTClaims 代理JWT声明
type AgentJWTClaims struct {
	AgentID      uint   `json:"agent_id"`
	UUID         string `json:"uuid"`
	Username     string `json:"username"`
	PasswordHash string `json:"pwd_hash"`
	TokenType    string `json:"typ,omitempty"`
	jwt.RegisteredClaims
}

var baseController = controllers.NewBaseController()

// getJWTSecret 动态获取当前的JWT密钥（与管理后台共用同一密钥）
// 安全防护：与 admin 版本保持一致的 fallback 链和空密钥拒绝机制
func getJWTSecret() []byte {
	// 1. 尝试从数据库设置获取
	settingsService := services.GetSettingsService()
	if secret := settingsService.GetJWTSecret(); secret != "" {
		return []byte(secret)
	}

	// 2. 尝试从配置文件获取（兼容旧配置）
	if secret := viper.GetString("security.jwt_secret"); secret != "" {
		return []byte(secret)
	}

	// 3. 如果仍未获取到，则记录严重错误并 panic，拒绝使用空/不安全密钥签名。
	logrus.Error("致命安全错误: 无法获取有效的 JWT 密钥，请检查数据库设置或重新安装系统。系统拒绝以不安全模式运行。")
	panic("JWT secret 不可用，拒绝以不安全模式签发/校验令牌")
}

// generateAgentToken 生成代理JWT令牌
func generateAgentToken(agent *models.Agent) (string, error) {
	passwordHashDigest := utils.GenerateSHA256Hash(agent.Password)
	claims := AgentJWTClaims{
		AgentID:      agent.ID,
		UUID:         agent.UUID,
		Username:     agent.Username,
		PasswordHash: passwordHashDigest,
		TokenType:    "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "NetworkAuth-Agent",
			Subject:   agent.Username,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(getJWTSecret())
}

// parseAgentToken 解析代理JWT令牌
func parseAgentToken(tokenString string) (*AgentJWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AgentJWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return getJWTSecret(), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*AgentJWTClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("invalid token")
}

// AgentAuthRequired 代理认证中间件
func AgentAuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录或会话已过期"})
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := parseAgentToken(tokenStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录或会话已过期"})
			c.Abort()
			return
		}

		// 验证代理仍然存在且启用
		agent, err := services.GetAgentByUUID(claims.UUID)
		if err != nil || agent.Status != models.AgentStatusEnabled {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "账号不可用"})
			c.Abort()
			return
		}

		// 验证密码未变更
		currentHash := utils.GenerateSHA256Hash(agent.Password)
		if currentHash != claims.PasswordHash {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "密码已变更，请重新登录"})
			c.Abort()
			return
		}

		c.Set("agent_id", agent.ID)
		c.Set("agent_uuid", agent.UUID)
		c.Set("agent_username", agent.Username)
		c.Set("agent", agent)
		c.Next()
	}
}

// RequireAgentPermission 权限校验中间件：在路由级别控制代理可执行的操作。
func RequireAgentPermission(permKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		agent := c.MustGet("agent").(*models.Agent)
		if !services.HasAgentPermission(agent.ID, permKey) {
			c.JSON(http.StatusOK, gin.H{"code": 1, "msg": "无权限执行此操作"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// LoginHandler 代理登录
func LoginHandler(c *gin.Context) {
	var req struct {
		Username     string `json:"username"`
		Password     string `json:"password"`
		Captcha      string `json:"captcha"`
		CaptchaToken string `json:"captcha_token"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}

	// 登录失败锁定检查（与管理后台共享同一套锁定机制和设置）
	lockKey := "agent:" + c.ClientIP() + "|" + req.Username
	if locked, remaining := adminctl.CheckLoginLock(lockKey); locked {
		baseController.HandleValidationError(c, fmt.Sprintf("登录失败次数过多，请%d分钟后再试", int(remaining.Minutes())+1))
		return
	}

	// 验证码校验（与管理后台共用同一套验证码设置）
	if !adminctl.VerifyCaptcha(c, req.Captcha, req.CaptchaToken) {
		baseController.HandleValidationError(c, "验证码错误或已失效")
		return
	}

	result, err := services.AuthenticateAgent(req.Username, req.Password)
	if err != nil {
		adminctl.RecordLoginFail(lockKey)
		baseController.HandleValidationError(c, err.Error())
		return
	}

	// 登录成功，清除失败计数
	adminctl.ClearLoginFails(lockKey)

	token, err := generateAgentToken(result.Agent)
	if err != nil {
		baseController.HandleInternalError(c, "生成令牌失败", err)
		return
	}

	baseController.HandleSuccess(c, "登录成功", gin.H{
		"token":      token,
		"expires_at": result.ExpiresAt.Format("2006-01-02 15:04:05"),
		"agent": gin.H{
			"id":       result.Agent.ID,
			"uuid":     result.Agent.UUID,
			"username": result.Agent.Username,
			"balance":  result.Agent.Balance,
			"level":    result.Agent.Level,
		},
	})
}

// ProfileHandler 代理个人信息
func ProfileHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	baseController.HandleSuccess(c, "success", gin.H{
		"id":        agent.ID,
		"uuid":      agent.UUID,
		"username":  agent.Username,
		"balance":   agent.Balance,
		"level":     agent.Level,
		"app_uuids": agent.AppUUIDs,
		"remark":    agent.Remark,
	})
}

// LogoutHandler 代理退出
func LogoutHandler(c *gin.Context) {
	baseController.HandleSuccess(c, "退出成功", nil)
}

// AgentAppsHandler 返回当前代理可用的应用列表（含真实名称）
func AgentAppsHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)

	db, ok := baseController.GetDB(c)
	if !ok {
		return
	}

	// 解析代理的 app_uuids
	appUUIDs := strings.Split(agent.AppUUIDs, ",")
	uuidSet := make(map[string]bool)
	for _, u := range appUUIDs {
		u = strings.TrimSpace(u)
		if u != "" {
			uuidSet[u] = true
		}
	}
	if len(uuidSet) == 0 {
		baseController.HandleSuccess(c, "success", []interface{}{})
		return
	}

	uuids := make([]string, 0, len(uuidSet))
	for u := range uuidSet {
		uuids = append(uuids, u)
	}

	var apps []struct {
		ID   uint   `json:"id"`
		UUID string `json:"uuid"`
		Name string `json:"name"`
	}
	db.Model(&models.App{}).
		Select("id, uuid, name").
		Where("uuid IN ?", uuids).
		Order("name ASC").
		Find(&apps)

	baseController.HandleSuccess(c, "success", apps)
}

// ============================================================================
// 代理仪表盘
// ============================================================================

// DashboardHandler 代理仪表盘统计
func DashboardHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)

	// 统计下级代理数、卡密数、开卡记录数
	subAgentCount, _ := services.CountSubAgents(agent.ID)
	cardRecordCount, _ := services.CountAgentCardRecords(agent.ID)

	// 获取各应用余额
	appBalances, _ := services.GetAgentAppBalances(agent.ID)

	baseController.HandleSuccess(c, "success", gin.H{
		"balance":           agent.Balance,
		"app_balances":      appBalances,
		"sub_agent_count":   subAgentCount,
		"card_record_count": cardRecordCount,
		"level":             agent.Level,
		"username":          agent.Username,
		"app_uuids":         agent.AppUUIDs,
	})
}

// ============================================================================
// 下级代理管理
// ============================================================================

// SubAgentListHandler 下级代理列表
func SubAgentListHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	page, limit := baseController.GetPaginationParams(c)
	appUUID := strings.TrimSpace(c.Query("app_uuid"))
	search := strings.TrimSpace(c.Query("search"))

	results, total, err := services.ListAgents(page, limit, agent.ID, appUUID, search)
	if err != nil {
		baseController.HandleInternalError(c, "查询失败", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":  0,
		"msg":   "success",
		"count": total,
		"data":  results,
	})
}

// SubAgentCreateHandler 创建下级代理
func SubAgentCreateHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)

	// 检查权限
	if !services.HasAgentPermission(agent.ID, models.PermSubAgentCreate) {
		baseController.HandleValidationError(c, "无权限")
		return
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		AppUUIDs string `json:"app_uuids"`
		Remark   string `json:"remark"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !baseController.ValidateRequired(c, map[string]interface{}{
		"代理账号": req.Username,
		"代理密码": req.Password,
	}) {
		return
	}

	// 下级代理的AppUUIDs必须是当前代理AppUUIDs的子集
	if req.AppUUIDs != "" && agent.AppUUIDs != "" {
		parentApps := strings.Split(agent.AppUUIDs, ",")
		childApps := strings.Split(req.AppUUIDs, ",")
		parentSet := make(map[string]bool)
		for _, a := range parentApps {
			parentSet[strings.TrimSpace(a)] = true
		}
		for _, a := range childApps {
			if !parentSet[strings.TrimSpace(a)] {
				baseController.HandleValidationError(c, "下级代理的应用权限不能超出自身范围")
				return
			}
		}
	}

	subAgent, err := services.CreateAgent(services.CreateAgentInput{
		ParentID:   agent.ID,
		ParentUUID: agent.UUID,
		Level:      agent.Level + 1,
		Username:   req.Username,
		Password:   req.Password,
		AppUUIDs:   req.AppUUIDs,
		Remark:     req.Remark,
	})
	if err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "创建成功", gin.H{"id": subAgent.ID, "uuid": subAgent.UUID})
}

// SubAgentBalancesHandler 获取下级代理各应用余额
func SubAgentBalancesHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	agentIDStr := c.Query("agent_id")
	if agentIDStr == "" {
		baseController.HandleValidationError(c, "代理ID不能为空")
		return
	}
	var agentID uint
	fmt.Sscanf(agentIDStr, "%d", &agentID)

	if !services.IsSubAgentOf(agentID, agent.ID) {
		baseController.HandleValidationError(c, "目标代理不是您的下级")
		return
	}

	balances, err := services.GetAgentAppBalances(agentID)
	if err != nil {
		baseController.HandleInternalError(c, "查询余额失败", err)
		return
	}
	baseController.HandleSuccess(c, "success", balances)
}

// SubAgentRechargeHandler 下级代理充值
func SubAgentRechargeHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)

	if !services.HasAgentPermission(agent.ID, models.PermSubAgentRecharge) {
		baseController.HandleValidationError(c, "无权限")
		return
	}

	var req struct {
		ID       uint    `json:"id"`
		Type     int     `json:"type"`
		Amount   float64 `json:"amount"`
		AppUUIDs string  `json:"app_uuids"`
		Remark   string  `json:"remark"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}

	// 验证目标代理是当前代理的下级
	if !services.IsSubAgentOf(req.ID, agent.ID) {
		baseController.HandleValidationError(c, "目标代理不是您的下级")
		return
	}

	// 如果是充值，从当前代理的各应用余额分别扣除
	if req.Type == models.AgentRechargeTypeRecharge {
		// 先扣自己（按应用分别扣）
		if _, err := services.AgentRecharge(agent.ID, models.AgentRechargeTypeDeduct, req.Amount, req.AppUUIDs, agent.Username, "给下级代理充值"); err != nil {
			baseController.HandleValidationError(c, err.Error())
			return
		}
	}

	// 再给下级充值（按应用分别加）
	_, err := services.AgentRecharge(req.ID, req.Type, req.Amount, req.AppUUIDs, agent.Username, req.Remark)
	if err != nil {
		// 回滚：如果是充值失败，把扣除的余额加回来
		if req.Type == models.AgentRechargeTypeRecharge {
			services.AgentRecharge(agent.ID, models.AgentRechargeTypeRecharge, req.Amount, req.AppUUIDs, agent.Username, "充值失败回滚")
		}
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "操作成功", nil)
}

// SubAgentCardConfigListHandler 下级代理卡密配置列表
// 只返回上级代理（当前登录代理）已启用的卡密配置
func SubAgentCardConfigListHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	agentIDStr := c.Query("agent_id")
	var agentID uint
	fmt.Sscanf(agentIDStr, "%d", &agentID)

	// 获取当前代理（上级）已启用的卡密配置
	parentConfigs, err := services.ListAgentCardConfigs(agent.ID, "")
	if err != nil {
		baseController.HandleInternalError(c, "查询失败", err)
		return
	}
	// 获取下级代理已有的配置，建立映射：app_uuid|card_package_id -> config
	subConfigs, err := services.ListAgentCardConfigs(agentID, "")
	if err != nil {
		baseController.HandleInternalError(c, "查询失败", err)
		return
	}
	subConfigMap := make(map[string]services.AgentCardConfigResult)
	for _, sc := range subConfigs {
		key := sc.AppUUID + "|" + fmt.Sprintf("%d", sc.CardPackageID)
		subConfigMap[key] = sc
	}

	type CardConfigItem struct {
		AppUUID         string  `json:"app_uuid"`
		AppName         string  `json:"app_name"`
		CardPackageID   uint    `json:"card_package_id"`
		CardPackageUUID string  `json:"card_package_uuid"`
		PackageName     string  `json:"package_name"`
		PackageDuration int     `json:"package_duration"`
		MarketPrice     float64 `json:"market_price"`
		AgentPrice      float64 `json:"agent_price"`
		AgentPriceType  int     `json:"agent_price_type"`
		Enabled         bool    `json:"enabled"`
	}

	// 以下级代理已有配置优先；对上级已启用但下级尚无记录的套餐，返回默认项
	// （未启用，继承上级市场价与代理价作为参考/底价），确保新建下级代理也能看到可用套餐
	appUUIDSet := make(map[string]struct{})
	merged := make([]services.AgentCardConfigResult, 0, len(parentConfigs))
	for _, pc := range parentConfigs {
		if !pc.Enabled {
			continue
		}
		key := pc.AppUUID + "|" + fmt.Sprintf("%d", pc.CardPackageID)
		if sc, ok := subConfigMap[key]; ok {
			merged = append(merged, sc)
		} else {
			merged = append(merged, services.AgentCardConfigResult{
				AgentCardConfig: models.AgentCardConfig{
					AgentID:         agentID,
					AppUUID:         pc.AppUUID,
					CardPackageID:   pc.CardPackageID,
					CardPackageUUID: pc.CardPackageUUID,
					MarketPrice:     pc.MarketPrice,
					AgentPrice:      pc.AgentPrice,
					AgentPriceType:  pc.AgentPriceType,
					Enabled:         false,
				},
				PackageName:     pc.PackageName,
				PackageDuration: pc.PackageDuration,
			})
		}
		if pc.AppUUID != "" {
			appUUIDSet[pc.AppUUID] = struct{}{}
		}
	}

	// 批量查 app 名称
	appNameMap := make(map[string]string)
	if len(appUUIDSet) > 0 {
		db, ok := baseController.GetDB(c)
		if !ok {
			return
		}
		appUUIDs := make([]string, 0, len(appUUIDSet))
		for u := range appUUIDSet {
			appUUIDs = append(appUUIDs, u)
		}
		var apps []models.App
		db.Where("uuid IN ?", appUUIDs).Select("uuid, name").Find(&apps)
		for _, a := range apps {
			appNameMap[a.UUID] = a.Name
		}
	}

	results := make([]CardConfigItem, 0, len(merged))
	for _, f := range merged {
		results = append(results, CardConfigItem{
			AppUUID:         f.AppUUID,
			AppName:         appNameMap[f.AppUUID],
			CardPackageID:   f.CardPackageID,
			CardPackageUUID: f.CardPackageUUID,
			PackageName:     f.PackageName,
			PackageDuration: f.PackageDuration,
			MarketPrice:     f.MarketPrice,
			AgentPrice:      f.AgentPrice,
			AgentPriceType:  f.AgentPriceType,
			Enabled:         f.Enabled,
		})
	}
	baseController.HandleSuccess(c, "success", results)
}

// SubAgentCardConfigSaveHandler 保存下级代理卡密配置
func SubAgentCardConfigSaveHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)

	if !services.HasAgentPermission(agent.ID, models.PermSubAgentConfig) {
		baseController.HandleValidationError(c, "无权限")
		return
	}

	var req struct {
		AgentID uint                    `json:"agent_id"`
		Configs []models.AgentCardConfig `json:"configs"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}

	// 验证目标代理是当前代理的下级
	if !services.IsSubAgentOf(req.AgentID, agent.ID) {
		baseController.HandleValidationError(c, "目标代理不是您的下级")
		return
	}

	// parentAgentID=agent.ID 用于校验代理价不低于自身
	if err := services.SaveAgentCardConfig(req.AgentID, agent.ID, req.Configs); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "保存成功", nil)
}

// SubAgentPermissionListHandler 下级代理权限列表
// 只返回当前代理（上级）已启用的权限，使用下级的 enabled 状态
func SubAgentPermissionListHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	agentIDStr := c.Query("agent_id")
	var agentID uint
	fmt.Sscanf(agentIDStr, "%d", &agentID)

	// 获取当前代理（上级）的权限列表，过滤 enabled=true
	parentPerms, err := services.GetAgentPermissions(agent.ID)
	if err != nil {
		baseController.HandleInternalError(c, "查询失败", err)
		return
	}
	parentEnabledSet := make(map[string]bool)
	for _, p := range parentPerms {
		if p.Enabled {
			parentEnabledSet[p.PermissionKey] = true
		}
	}

	// 获取下级代理的权限列表
	perms, err := services.GetAgentPermissions(agentID)
	if err != nil {
		baseController.HandleInternalError(c, "查询失败", err)
		return
	}
	permMap := make(map[string]bool)
	for _, p := range perms {
		permMap[p.PermissionKey] = p.Enabled
	}

	// 只保留上级已启用的权限项，使用下级的 enabled 状态
	allPerms := models.AllAgentPermissions()
	type PermResult struct {
		Key     string `json:"key"`
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
	}
	results := make([]PermResult, 0, len(allPerms))
	for _, p := range allPerms {
		if parentEnabledSet[p.Key] {
			results = append(results, PermResult{Key: p.Key, Name: p.Name, Enabled: permMap[p.Key]})
		}
	}
	baseController.HandleSuccess(c, "success", results)
}

// SubAgentPermissionSaveHandler 保存下级代理权限
func SubAgentPermissionSaveHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)

	var req struct {
		AgentID uint            `json:"agent_id"`
		Perms   map[string]bool `json:"perms"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !services.IsSubAgentOf(req.AgentID, agent.ID) {
		baseController.HandleValidationError(c, "目标代理不是您的下级")
		return
	}
	if err := services.SaveAgentPermissions(req.AgentID, req.Perms); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "保存成功", nil)
}

// ============================================================================
// 代理开卡记录
// ============================================================================

// AgentCardListHandler 代理卡密列表（含下级代理的卡密）
func AgentCardListHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	page, limit := baseController.GetPaginationParams(c)
	appUUID := strings.TrimSpace(c.Query("app_uuid"))
	search := strings.TrimSpace(c.Query("search"))
	status := strings.TrimSpace(c.Query("status"))
	batchNo := strings.TrimSpace(c.Query("batch_no"))

	results, total, err := services.ListAgentCards(page, limit, agent.ID, appUUID, search, status, batchNo)
	if err != nil {
		baseController.HandleInternalError(c, "查询失败", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":  0,
		"msg":   "success",
		"count": total,
		"data":  results,
	})
}

// SubAgentCardRecordListHandler 下级代理开卡记录列表（不含自己）
func SubAgentCardRecordListHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	page, limit := baseController.GetPaginationParams(c)
	search := strings.TrimSpace(c.Query("search"))
	appUUID := strings.TrimSpace(c.Query("app_uuid"))

	results, total, err := services.ListSubAgentCardRecords(page, limit, agent.ID, search, appUUID)
	if err != nil {
		baseController.HandleInternalError(c, "查询失败", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":  0,
		"msg":   "success",
		"count": total,
		"data":  results,
	})
}

// CardRecordListHandler 代理开卡记录（含下级）
func CardRecordListHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	page, limit := baseController.GetPaginationParams(c)
	appUUID := strings.TrimSpace(c.Query("app_uuid"))
	agentUUID := strings.TrimSpace(c.Query("agent_uuid"))

	results, total, err := services.ListAgentCardRecords(page, limit, agent.ID, true, appUUID, agentUUID)
	if err != nil {
		baseController.HandleInternalError(c, "查询失败", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":  0,
		"msg":   "success",
		"count": total,
		"data":  results,
	})
}

// AgentCardFreezeHandler 代理冻结卡密
func AgentCardFreezeHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		IDs []uint `json:"ids"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if len(req.IDs) == 0 {
		baseController.HandleValidationError(c, "请选择要冻结的卡密")
		return
	}
	if err := services.AgentFreezeCards(agent.ID, req.IDs); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "冻结成功", nil)
}

// AgentCardUnfreezeHandler 代理解冻卡密
func AgentCardUnfreezeHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		IDs []uint `json:"ids"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if len(req.IDs) == 0 {
		baseController.HandleValidationError(c, "请选择要解冻的卡密")
		return
	}
	if err := services.AgentUnfreezeCards(agent.ID, req.IDs); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "解冻成功", nil)
}

// AgentCardBatchDeleteHandler 代理批量删除卡密
func AgentCardBatchDeleteHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		IDs []uint `json:"ids"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if len(req.IDs) == 0 {
		baseController.HandleValidationError(c, "请选择要删除的卡密")
		return
	}
	if err := services.AgentDeleteCards(agent.ID, req.IDs); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "删除成功", nil)
}

// AgentCardExportHandler 代理导出卡密
func AgentCardExportHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		IDs     []uint `json:"ids"`
		AppUUID string `json:"app_uuid"`
		BatchNo string `json:"batch_no"`
		Status  string `json:"status"`
		Search  string `json:"search"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	results, err := services.AgentExportCards(agent.ID, req.IDs, req.AppUUID, req.BatchNo, req.Status, req.Search)
	if err != nil {
		baseController.HandleInternalError(c, "导出失败", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": results,
	})
}

// AgentCardCreateHandler 代理批量制卡（扣余额）
func AgentCardCreateHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		AppUUID     string `json:"app_uuid"`
		Prefix      string `json:"prefix"`
		Length      int    `json:"length"`
		Count       int    `json:"count"`
		PackageUUID string `json:"package_uuid"`
		Remark      string `json:"remark"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !baseController.ValidateRequired(c, map[string]interface{}{
		"应用UUID": req.AppUUID,
		"套餐":     req.PackageUUID,
	}) {
		return
	}
	if req.Count <= 0 {
		baseController.HandleValidationError(c, "生成数量必须大于0")
		return
	}
	if req.Length <= 0 {
		req.Length = 16
	}
	cards, batchNo, err := services.AgentBatchCreateCards(
		agent.ID,
		strings.TrimSpace(req.AppUUID),
		strings.TrimSpace(req.Prefix),
		req.Length,
		req.Count,
		strings.TrimSpace(req.PackageUUID),
		strings.TrimSpace(req.Remark),
	)
	if err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "制卡成功", gin.H{
		"batch_no": batchNo,
		"count":    len(cards),
	})
}

// AgentCardDeleteBatchHandler 代理按批次删除卡密
func AgentCardDeleteBatchHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		AppUUID string `json:"app_uuid"`
		BatchNo string `json:"batch_no"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !baseController.ValidateRequired(c, map[string]interface{}{
		"应用UUID": req.AppUUID,
		"批次号":    req.BatchNo,
	}) {
		return
	}
	affected, err := services.AgentDeleteCardsByBatch(agent.ID, strings.TrimSpace(req.AppUUID), strings.TrimSpace(req.BatchNo))
	if err != nil {
		baseController.HandleInternalError(c, "删除失败", err)
		return
	}
	baseController.HandleSuccess(c, "删除成功", gin.H{"count": affected})
}

// AgentCardPackagesHandler 获取代理已启用的卡密套餐列表（用于制卡下拉）
func AgentCardPackagesHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	appUUID := strings.TrimSpace(c.Query("app_uuid"))
	results, err := services.GetAgentEnabledCardPackages(agent.ID, appUUID)
	if err != nil {
		baseController.HandleInternalError(c, "查询失败", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": results,
	})
}

// RechargeRecordListHandler 代理充值记录
func RechargeRecordListHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	page, limit := baseController.GetPaginationParams(c)

	records, total, err := services.ListAgentRechargeRecords(page, limit, agent.ID)
	if err != nil {
		baseController.HandleInternalError(c, "查询失败", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":  0,
		"msg":   "success",
		"count": total,
		"data":  records,
	})
}

// ChangePasswordHandler 代理修改密码
func ChangePasswordHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}

	// 验证旧密码
	result, err := services.AuthenticateAgent(agent.Username, req.OldPassword)
	if err != nil {
		baseController.HandleValidationError(c, "原密码错误")
		return
	}
	_ = result

	if err := services.ResetAgentPassword(agent.ID, req.NewPassword); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "密码修改成功", nil)
}

// ============================================================================
// 下级代理管理（编辑/重置密码/修改备注/启用禁用/删除）
// ============================================================================

// SubAgentEditHandler 编辑下级代理（修改所属应用）
func SubAgentEditHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)

	var req struct {
		ID       uint   `json:"id"`
		AppUUIDs string `json:"app_uuids"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !services.IsSubAgentOf(req.ID, agent.ID) {
		baseController.HandleValidationError(c, "目标代理不是您的下级")
		return
	}

	// 下级代理的 AppUUIDs 必须是当前代理 AppUUIDs 的子集
	if req.AppUUIDs != "" && agent.AppUUIDs != "" {
		parentApps := strings.Split(agent.AppUUIDs, ",")
		childApps := strings.Split(req.AppUUIDs, ",")
		parentSet := make(map[string]bool)
		for _, a := range parentApps {
			parentSet[strings.TrimSpace(a)] = true
		}
		for _, a := range childApps {
			if !parentSet[strings.TrimSpace(a)] {
				baseController.HandleValidationError(c, "下级代理的应用权限不能超出自身范围")
				return
			}
		}
	}

	if err := services.UpdateAgentApps(req.ID, req.AppUUIDs); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "更新成功", nil)
}

// SubAgentResetPasswordHandler 重置下级代理密码
func SubAgentResetPasswordHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)

	var req struct {
		ID       uint   `json:"id"`
		Password string `json:"password"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !services.IsSubAgentOf(req.ID, agent.ID) {
		baseController.HandleValidationError(c, "目标代理不是您的下级")
		return
	}
	if err := services.ResetAgentPassword(req.ID, req.Password); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "密码已重置", nil)
}

// SubAgentUpdateRemarkHandler 修改下级代理备注
func SubAgentUpdateRemarkHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)

	var req struct {
		ID     uint   `json:"id"`
		Remark string `json:"remark"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !services.IsSubAgentOf(req.ID, agent.ID) {
		baseController.HandleValidationError(c, "目标代理不是您的下级")
		return
	}
	if err := services.UpdateAgentRemark(req.ID, req.Remark); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "备注已更新", nil)
}

// SubAgentSetStatusHandler 启用/禁用下级代理
func SubAgentSetStatusHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)

	var req struct {
		ID     uint `json:"id"`
		Status int  `json:"status"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !services.IsSubAgentOf(req.ID, agent.ID) {
		baseController.HandleValidationError(c, "目标代理不是您的下级")
		return
	}
	if err := services.UpdateAgentStatus(req.ID, req.Status); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "操作成功", nil)
}

// SubAgentDeleteHandler 删除下级代理
func SubAgentDeleteHandler(c *gin.Context) {
	agent := c.MustGet("agent").(*models.Agent)

	var req struct {
		ID uint `json:"id"`
	}
	if !baseController.BindJSON(c, &req) {
		return
	}
	if !services.IsSubAgentOf(req.ID, agent.ID) {
		baseController.HandleValidationError(c, "目标代理不是您的下级")
		return
	}
	if err := services.DeleteAgent(req.ID); err != nil {
		baseController.HandleValidationError(c, err.Error())
		return
	}
	baseController.HandleSuccess(c, "删除成功", nil)
}

// logAgentErr 便捷错误日志
func logAgentErr(c *gin.Context, msg string, err error) {
	logrus.WithError(err).WithField("path", c.Request.URL.Path).Error(msg)
}
