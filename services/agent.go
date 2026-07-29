package services

import (
	"NetworkAuth/database"
	"NetworkAuth/models"
	"NetworkAuth/utils"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// ============================================================================
// 代理服务
// ============================================================================

// CreateAgentInput 创建代理参数。
type CreateAgentInput struct {
	ParentID   uint
	ParentUUID string
	Level      int
	Username   string
	Password   string
	AppUUIDs   string
	Remark     string
}

// CreateAgent 创建代理账号。
func CreateAgent(in CreateAgentInput) (*models.Agent, error) {
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" {
		return nil, errors.New("代理账号不能为空")
	}
	if in.Password == "" {
		return nil, errors.New("代理密码不能为空")
	}

	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}

	// 检查用户名唯一
	var count int64
	if err := db.Model(&models.Agent{}).Where("username = ?", in.Username).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New("代理账号已存在")
	}

	salt, err := utils.GenerateRandomSalt()
	if err != nil {
		return nil, err
	}
	hashed, err := utils.HashPasswordWithSalt(in.Password, salt)
	if err != nil {
		return nil, err
	}

	agent := models.Agent{
		ParentID:     in.ParentID,
		ParentUUID:   in.ParentUUID,
		Username:     in.Username,
		Password:     hashed,
		PasswordSalt: salt,
		Status:       models.AgentStatusEnabled,
		Level:        in.Level,
		AppUUIDs:     in.AppUUIDs,
		Remark:       in.Remark,
	}
	if err := db.Create(&agent).Error; err != nil {
		return nil, err
	}

	// 生成树形排序路径：parent_id=0 时为 /<id>/，否则为 父级sort_path + <id>/
	if in.ParentID == 0 {
		agent.SortPath = fmt.Sprintf("/%d/", agent.ID)
	} else {
		var parent models.Agent
		if err := db.Select("sort_path").First(&parent, in.ParentID).Error; err != nil {
			return nil, fmt.Errorf("查询父级代理失败: %w", err)
		}
		agent.SortPath = fmt.Sprintf("%s%d/", parent.SortPath, agent.ID)
	}
	if err := db.Model(&agent).Update("sort_path", agent.SortPath).Error; err != nil {
		return nil, err
	}

	// 初始化全部权限：顶级代理（管理员直接创建）默认全部启用；下级代理默认全部关闭
	perms := models.AllAgentPermissions()
	defaultEnabled := in.ParentID == 0
	rows := make([]models.AgentPermission, len(perms))
	for i, p := range perms {
		rows[i] = models.AgentPermission{
			AgentID:       agent.ID,
			PermissionKey: p.Key,
			Enabled:       defaultEnabled,
		}
	}
	db.CreateInBatches(rows, 100)

	return &agent, nil
}

// AgentListResult 代理列表项（带额外统计字段）。
type AgentListResult struct {
	models.Agent
	AppNames       string `json:"app_names"`
	SubAgentCount  int64  `json:"sub_agent_count"`
	CardCount      int64  `json:"card_count"`
	ParentUsername string `json:"parent_username"`
}

// ListAgents 分页查询代理列表。
// parentID=0 查全部（管理员视角）；parentID>0 查该代理的所有下级（含孙级，树形深度优先排序）。
func ListAgents(page, limit int, parentID uint, appUUID, search string) ([]AgentListResult, int64, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, 0, err
	}

	q := db.Model(&models.Agent{})
	if parentID > 0 {
		// 通过 sort_path 前缀匹配查所有下级（含孙级），而非仅直接子级
		var parent models.Agent
		if err := db.Select("sort_path").First(&parent, parentID).Error; err != nil {
			return nil, 0, err
		}
		parentPath := parent.SortPath
		if parentPath == "" || parentPath == "/" {
			parentPath = fmt.Sprintf("/%d/", parentID)
		}
		q = q.Where("sort_path LIKE ?", parentPath+"%").Where("id != ?", parentID)
	}
	if appUUID != "" {
		q = q.Where("app_uuids LIKE ?", "%"+appUUID+"%")
	}
	if search = strings.TrimSpace(search); search != "" {
		q = q.Where("username LIKE ? OR remark LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	var agents []models.Agent
	if err := q.Order("sort_path ASC").Offset((page - 1) * limit).Limit(limit).Find(&agents).Error; err != nil {
		return nil, 0, err
	}

	// 批量查父级用户名
	parentIDs := make([]uint, 0)
	for _, a := range agents {
		if a.ParentID > 0 {
			parentIDs = append(parentIDs, a.ParentID)
		}
	}
	parentNames := make(map[uint]string)
	if len(parentIDs) > 0 {
		var parents []models.Agent
		db.Where("id IN ?", parentIDs).Select("id, username").Find(&parents)
		for _, p := range parents {
			parentNames[p.ID] = p.Username
		}
	}

	// 批量查应用名称（app_uuids 逗号分隔 → 应用名）
	appUUIDSet := make(map[string]struct{})
	for _, a := range agents {
		for _, uuid := range strings.Split(a.AppUUIDs, ",") {
			uuid = strings.TrimSpace(uuid)
			if uuid != "" {
				appUUIDSet[uuid] = struct{}{}
			}
		}
	}
	appNameMap := make(map[string]string)
	if len(appUUIDSet) > 0 {
		appUUIDs := make([]string, 0, len(appUUIDSet))
		for uuid := range appUUIDSet {
			appUUIDs = append(appUUIDs, uuid)
		}
		var apps []models.App
		db.Where("uuid IN ?", appUUIDs).Select("uuid, name").Find(&apps)
		for _, app := range apps {
			appNameMap[app.UUID] = app.Name
		}
	}

	results := make([]AgentListResult, len(agents))
	for i, a := range agents {
		var subCount, cardCount int64
		db.Model(&models.Agent{}).Where("parent_id = ?", a.ID).Count(&subCount)
		// 卡密数暂不精确统计（代理开卡记录）
		db.Model(&models.AgentCardRecord{}).Where("agent_id = ?", a.ID).Count(&cardCount)

		// 计算 app_names：逗号分隔的 UUID → 应用名
		var nameParts []string
		for _, uuid := range strings.Split(a.AppUUIDs, ",") {
			uuid = strings.TrimSpace(uuid)
			if uuid == "" {
				continue
			}
			if name, ok := appNameMap[uuid]; ok && name != "" {
				nameParts = append(nameParts, name)
			} else {
				nameParts = append(nameParts, uuid)
			}
		}

		results[i] = AgentListResult{
			Agent:          a,
			AppNames:       strings.Join(nameParts, "、"),
			SubAgentCount:  subCount,
			CardCount:      cardCount,
			ParentUsername: parentNames[a.ParentID],
		}
	}
	return results, total, nil
}

// GetAgentByID 按ID查代理。
func GetAgentByID(id uint) (*models.Agent, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}
	var agent models.Agent
	if err := db.First(&agent, id).Error; err != nil {
		return nil, errors.New("代理不存在")
	}
	return &agent, nil
}

// UpdateAgentStatus 更新代理状态。
func UpdateAgentStatus(id uint, status int) error {
	if status != models.AgentStatusEnabled && status != models.AgentStatusDisabled {
		return errors.New("无效的状态值")
	}
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	return db.Model(&models.Agent{}).Where("id = ?", id).Update("status", status).Error
}

// UpdateAgentRemark 更新代理备注。
func UpdateAgentRemark(id uint, remark string) error {
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	return db.Model(&models.Agent{}).Where("id = ?", id).Update("remark", remark).Error
}

// UpdateAgentApps 更新代理的授权应用（逗号分隔的UUID字符串）。
func UpdateAgentApps(id uint, appUUIDs string) error {
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	return db.Model(&models.Agent{}).Where("id = ?", id).Update("app_uuids", appUUIDs).Error
}

// DeleteAgent 删除代理（仅允许删除无下级的代理）。
func DeleteAgent(id uint) error {
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	var subCount int64
	db.Model(&models.Agent{}).Where("parent_id = ?", id).Count(&subCount)
	if subCount > 0 {
		return errors.New("该代理下还有下级代理，无法删除")
	}
	return db.Transaction(func(tx *gorm.DB) error {
		tx.Where("agent_id = ?", id).Delete(&models.AgentCardConfig{})
		tx.Where("agent_id = ?", id).Delete(&models.AgentPermission{})
		tx.Where("agent_id = ?", id).Delete(&models.AgentRechargeRecord{})
		return tx.Delete(&models.Agent{}, id).Error
	})
}

// ResetAgentPassword 重置代理密码。
func ResetAgentPassword(id uint, newPassword string) error {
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
	return db.Model(&models.Agent{}).Where("id = ?", id).Updates(map[string]interface{}{
		"password":       hashed,
		"password_salt":  salt,
	}).Error
}

// ============================================================================
// 代理按应用区分余额
// ============================================================================

// AgentBalanceResult 代理应用余额（带应用名称）。
type AgentBalanceResult struct {
	models.AgentBalance
	AppName string `json:"app_name"`
}

// getOrCreateAgentBalance 获取或创建代理某应用的余额记录（事务内使用）。
func getOrCreateAgentBalance(tx *gorm.DB, agentID uint, appUUID string) (*models.AgentBalance, error) {
	var bal models.AgentBalance
	err := tx.Where("agent_id = ? AND app_uuid = ?", agentID, appUUID).First(&bal).Error
	if err == nil {
		return &bal, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	bal = models.AgentBalance{
		AgentID: agentID,
		AppUUID: appUUID,
		Balance: 0,
	}
	if err := tx.Create(&bal).Error; err != nil {
		// 可能并发创建，再查一次
		if err2 := tx.Where("agent_id = ? AND app_uuid = ?", agentID, appUUID).First(&bal).Error; err2 != nil {
			return nil, err2
		}
		return &bal, nil
	}
	return &bal, nil
}

// recalcAgentTotalBalance 重新计算代理所有应用余额之和，并更新 Agent.Balance 字段。
func recalcAgentTotalBalance(tx *gorm.DB, agentID uint) (float64, error) {
	var total float64
	if err := tx.Model(&models.AgentBalance{}).
		Where("agent_id = ?", agentID).
		Select("COALESCE(SUM(balance), 0)").Scan(&total).Error; err != nil {
		return 0, err
	}
	if err := tx.Model(&models.Agent{}).Where("id = ?", agentID).Update("balance", total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// GetAgentAppBalances 获取代理所有应用的余额列表（带应用名称）。
func GetAgentAppBalances(agentID uint) ([]AgentBalanceResult, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}

	// 先查代理的 app_uuids，只返回仍被授权的应用余额
	var agent models.Agent
	if err := db.Select("app_uuids").First(&agent, agentID).Error; err != nil {
		return nil, err
	}
	authorizedSet := make(map[string]bool)
	for _, u := range strings.Split(agent.AppUUIDs, ",") {
		u = strings.TrimSpace(u)
		if u != "" {
			authorizedSet[u] = true
		}
	}

	var bals []models.AgentBalance
	if err := db.Where("agent_id = ?", agentID).Find(&bals).Error; err != nil {
		return nil, err
	}
	// 过滤掉已取消授权的应用
	filtered := bals[:0]
	for _, b := range bals {
		if authorizedSet[b.AppUUID] {
			filtered = append(filtered, b)
		}
	}
	bals = filtered

	// 批量查应用名
	appUUIDSet := make(map[string]struct{})
	for _, b := range bals {
		appUUIDSet[b.AppUUID] = struct{}{}
	}
	appNameMap := make(map[string]string)
	if len(appUUIDSet) > 0 {
		uuids := make([]string, 0, len(appUUIDSet))
		for u := range appUUIDSet {
			uuids = append(uuids, u)
		}
		var apps []models.App
		db.Where("uuid IN ?", uuids).Select("uuid, name").Find(&apps)
		for _, a := range apps {
			appNameMap[a.UUID] = a.Name
		}
	}
	results := make([]AgentBalanceResult, len(bals))
	for i, b := range bals {
		results[i] = AgentBalanceResult{
			AgentBalance: b,
			AppName:      appNameMap[b.AppUUID],
		}
	}
	return results, nil
}

// GetAgentAppBalance 获取代理某应用的余额。
func GetAgentAppBalance(agentID uint, appUUID string) (float64, error) {
	db, err := database.GetDB()
	if err != nil {
		return 0, err
	}
	var bal models.AgentBalance
	if err := db.Where("agent_id = ? AND app_uuid = ?", agentID, appUUID).First(&bal).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, nil
		}
		return 0, err
	}
	return bal.Balance, nil
}

// ============================================================================
// 代理充值/扣款
// ============================================================================

// AgentRecharge 为代理充值或扣款（按应用区分）。
// appUUIDs 为逗号分隔的应用UUID列表；每个选中应用都加/扣全额 amount。
// operator 为操作人标识（管理员用户名或代理用户名）。
func AgentRecharge(agentID uint, rechargeType int, amount float64, appUUIDs string, operator, remark string) (*models.Agent, error) {
	if amount <= 0 {
		return nil, errors.New("金额必须大于0")
	}
	if rechargeType != models.AgentRechargeTypeRecharge && rechargeType != models.AgentRechargeTypeDeduct {
		return nil, errors.New("无效的充值类型")
	}

	// 解析应用列表
	appList := make([]string, 0)
	for _, u := range strings.Split(appUUIDs, ",") {
		u = strings.TrimSpace(u)
		if u != "" {
			appList = append(appList, u)
		}
	}
	if len(appList) == 0 {
		return nil, errors.New("请选择至少一个应用")
	}

	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}

	var agent models.Agent
	if err := db.First(&agent, agentID).Error; err != nil {
		return nil, errors.New("代理不存在")
	}

	// 扣款时先检查每个应用余额是否充足
	if rechargeType == models.AgentRechargeTypeDeduct {
		for _, appUUID := range appList {
			curBal, err := GetAgentAppBalance(agentID, appUUID)
			if err != nil {
				return nil, err
			}
			if curBal < amount {
				return nil, fmt.Errorf("应用余额不足（需要%.2f元，当前余额%.2f元）", amount, curBal)
			}
		}
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		// 逐个应用更新余额
		for _, appUUID := range appList {
			bal, err := getOrCreateAgentBalance(tx, agentID, appUUID)
			if err != nil {
				return err
			}
			newVal := bal.Balance
			if rechargeType == models.AgentRechargeTypeRecharge {
				newVal += amount
			} else {
				newVal -= amount
			}
			if err := tx.Model(bal).Update("balance", newVal).Error; err != nil {
				return err
			}
		}
		// 重算总余额并更新 Agent.Balance
		totalBal, err := recalcAgentTotalBalance(tx, agentID)
		if err != nil {
			return err
		}
		// 记录充值/扣款记录
		record := models.AgentRechargeRecord{
			AgentID:      agentID,
			AgentUUID:    agent.UUID,
			Type:         rechargeType,
			Amount:       amount,
			AppUUIDs:     appUUIDs,
			BalanceAfter: totalBal,
			Operator:     operator,
			Remark:       remark,
		}
		return tx.Create(&record).Error
	})
	if err != nil {
		return nil, err
	}

	// 重新读取代理获取最新余额
	db.First(&agent, agentID)
	return &agent, nil
}

// ListAgentRechargeRecords 代理充值记录列表。
func ListAgentRechargeRecords(page, limit int, agentID uint) ([]models.AgentRechargeRecord, int64, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, 0, err
	}
	q := db.Model(&models.AgentRechargeRecord{})
	if agentID > 0 {
		q = q.Where("agent_id = ?", agentID)
	}
	var total int64
	q.Count(&total)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	var records []models.AgentRechargeRecord
	q.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&records)
	return records, total, nil
}

// ============================================================================
// 代理卡密配置
// ============================================================================

// AgentCardConfigResult 卡密配置列表项（带套餐名称）。
type AgentCardConfigResult struct {
	models.AgentCardConfig
	PackageName    string `json:"package_name"`
	PackageDuration int   `json:"package_duration"`
}

// ListAgentCardConfigs 查询代理的卡密配置列表。
func ListAgentCardConfigs(agentID uint, appUUID string) ([]AgentCardConfigResult, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}
	q := db.Model(&models.AgentCardConfig{}).Where("agent_id = ?", agentID)
	if appUUID != "" {
		q = q.Where("app_uuid = ?", appUUID)
	}
	var configs []models.AgentCardConfig
	if err := q.Find(&configs).Error; err != nil {
		return nil, err
	}

	// 取套餐名称
	pkgIDs := make([]uint, len(configs))
	for i, c := range configs {
		pkgIDs[i] = c.CardPackageID
	}
	pkgMap := make(map[uint]models.CardPackage)
	if len(pkgIDs) > 0 {
		var pkgs []models.CardPackage
		db.Where("id IN ?", pkgIDs).Find(&pkgs)
		for _, p := range pkgs {
			pkgMap[p.ID] = p
		}
	}

	results := make([]AgentCardConfigResult, len(configs))
	for i, c := range configs {
		pkg := pkgMap[c.CardPackageID]
		results[i] = AgentCardConfigResult{
			AgentCardConfig: c,
			PackageName:     pkg.Name,
			PackageDuration: pkg.Duration,
		}
	}
	return results, nil
}

// SaveAgentCardConfig 保存代理卡密配置（新增或更新）。
// 如果 parentAgentID > 0，校验子代理的代理价不低于父代理的代理价。
func SaveAgentCardConfig(agentID uint, parentAgentID uint, cfgs []models.AgentCardConfig) error {
	if len(cfgs) == 0 {
		return errors.New("配置不能为空")
	}
	db, err := database.GetDB()
	if err != nil {
		return err
	}

	// 校验代理价不低于父代理（如果存在父代理）
	if parentAgentID > 0 {
		var parentConfigs []models.AgentCardConfig
		db.Where("agent_id = ? AND enabled = ?", parentAgentID, true).Find(&parentConfigs)
		parentPriceMap := make(map[uint]float64) // cardPackageID -> effectivePrice
		for _, pc := range parentConfigs {
			parentPriceMap[pc.CardPackageID] = models.EffectiveAgentPrice(pc.MarketPrice, pc.AgentPrice, pc.AgentPriceType)
		}
		for _, cfg := range cfgs {
			if !cfg.Enabled {
				continue
			}
			parentPrice, ok := parentPriceMap[cfg.CardPackageID]
			if !ok {
				return errors.New("上级代理未启用该套餐，无法配置")
			}
			childPrice := models.EffectiveAgentPrice(cfg.MarketPrice, cfg.AgentPrice, cfg.AgentPriceType)
			if childPrice < parentPrice {
				return fmt.Errorf("代理价不能低于上级代理的代理价（%.2f元）", parentPrice)
			}
		}
	}

	return db.Transaction(func(tx *gorm.DB) error {
		for _, cfg := range cfgs {
			cfg.AgentID = agentID
			// 查找是否已存在
			var existing models.AgentCardConfig
			result := tx.Where("agent_id = ? AND app_uuid = ? AND card_package_id = ?",
				cfg.AgentID, cfg.AppUUID, cfg.CardPackageID).First(&existing)
			if result.Error == gorm.ErrRecordNotFound {
				if err := tx.Create(&cfg).Error; err != nil {
					return err
				}
			} else if result.Error != nil {
				return result.Error
			} else {
				if err := tx.Model(&existing).Updates(map[string]interface{}{
					"market_price":     cfg.MarketPrice,
					"agent_price":      cfg.AgentPrice,
					"agent_price_type": cfg.AgentPriceType,
					"enabled":          cfg.Enabled,
				}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// ============================================================================
// 代理开卡记录
// ============================================================================

// AgentCardRecordResult 开卡记录列表项（带代理和应用名称）。
type AgentCardRecordResult struct {
	models.AgentCardRecord
	AgentUsername string `json:"agent_username"`
	AppName       string `json:"app_name"`
}

// ListAgentCardRecords 开卡记录列表。
// agentID=0 查全部（管理员视角）；agentID>0 查指定代理。
// includeSubAgents=true 时包含下级代理的记录。
func ListAgentCardRecords(page, limit int, agentID uint, includeSubAgents bool, appUUID, agentUUID string) ([]AgentCardRecordResult, int64, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, 0, err
	}

	q := db.Model(&models.AgentCardRecord{})
	if agentID > 0 {
		if includeSubAgents {
			// 收集所有下级代理ID（递归）
			agentIDs := []uint{agentID}
			collectSubAgentIDs(db, agentID, &agentIDs)
			q = q.Where("agent_id IN ?", agentIDs)
		} else {
			q = q.Where("agent_id = ?", agentID)
		}
	}
	if appUUID != "" {
		q = q.Where("app_uuid = ?", appUUID)
	}
	if agentUUID != "" {
		q = q.Where("agent_uuid = ?", agentUUID)
	}

	var total int64
	q.Count(&total)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	var records []models.AgentCardRecord
	q.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&records)

	// 批量取代理用户名和应用名
	agentIDs := make([]uint, 0)
	appUUIDs := make([]string, 0)
	for _, r := range records {
		agentIDs = append(agentIDs, r.AgentID)
		appUUIDs = append(appUUIDs, r.AppUUID)
	}
	agentMap := make(map[uint]string)
	if len(agentIDs) > 0 {
		var agents []models.Agent
		db.Where("id IN ?", agentIDs).Select("id, username").Find(&agents)
		for _, a := range agents {
			agentMap[a.ID] = a.Username
		}
	}
	appMap := make(map[string]string)
	if len(appUUIDs) > 0 {
		var apps []models.App
		db.Where("uuid IN ?", appUUIDs).Select("uuid, name").Find(&apps)
		for _, a := range apps {
			appMap[a.UUID] = a.Name
		}
	}

	results := make([]AgentCardRecordResult, len(records))
	for i, r := range records {
		results[i] = AgentCardRecordResult{
			AgentCardRecord: r,
			AgentUsername:   agentMap[r.AgentID],
			AppName:         appMap[r.AppUUID],
		}
	}
	return results, total, nil
}

// collectSubAgentIDs 递归收集下级代理ID。
func collectSubAgentIDs(db *gorm.DB, parentID uint, ids *[]uint) {
	var subs []models.Agent
	db.Where("parent_id = ?", parentID).Select("id").Find(&subs)
	for _, s := range subs {
		*ids = append(*ids, s.ID)
		collectSubAgentIDs(db, s.ID, ids)
	}
}

// CollectSubAgentIDs 导出版本：递归收集代理及其所有下级代理ID。
func CollectSubAgentIDs(db *gorm.DB, parentID uint, ids *[]uint) {
	collectSubAgentIDs(db, parentID, ids)
}

// ============================================================================
// 代理卡密列表
// ============================================================================

// AgentCardListResult 卡密列表项
type AgentCardListResult struct {
	models.Card
	AppName      string `json:"app_name"`
	PackageName  string `json:"package_name"`
	DurationText string `json:"duration_text"`
	UsedByName   string `json:"used_by_name"`
}

// formatCardDurationText 将面值分钟数格式化为便于展示的中文文案。
// Duration=-1 显示"永久"；其他按阈值用整除转换。
func formatCardDurationText(minutes int) string {
	if minutes == models.CardDurationPermanent {
		return "永久"
	}
	switch {
	case minutes < 60:
		return strconv.Itoa(minutes) + "分钟"
	case minutes < 1440:
		return strconv.Itoa(minutes/60) + "小时"
	case minutes < 43200:
		return strconv.Itoa(minutes/1440) + "天"
	case minutes < 1296000:
		return strconv.Itoa(minutes/43200) + "月"
	default:
		return strconv.Itoa(minutes/(365*24*60)) + "年"
	}
}

// ListAgentCards 查询代理的卡密列表（含下级代理的卡密）
// agentID>0 时查该代理及下级代理的卡密
func ListAgentCards(page, limit int, agentID uint, appUUID, search, status, batchNo string) ([]AgentCardListResult, int64, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, 0, err
	}

	// 1. 先从 agent_card_records 表查出该代理（含递归下级）的所有 card_uuid（去重）
	agentIDs := []uint{agentID}
	collectSubAgentIDs(db, agentID, &agentIDs)

	var cardUUIDs []string
	if err := db.Model(&models.AgentCardRecord{}).
		Where("agent_id IN ?", agentIDs).
		Distinct("card_uuid").
		Pluck("card_uuid", &cardUUIDs).Error; err != nil {
		return nil, 0, err
	}
	if len(cardUUIDs) == 0 {
		return []AgentCardListResult{}, 0, nil
	}

	// 2. 用这些 uuid 查 cards 表，支持 app_uuid/status/search(card_no LIKE)/batch_no 过滤
	q := db.Model(&models.Card{}).Where("uuid IN ?", cardUUIDs)
	if appUUID = strings.TrimSpace(appUUID); appUUID != "" {
		q = q.Where("app_uuid = ?", appUUID)
	}
	if batchNo = strings.TrimSpace(batchNo); batchNo != "" {
		q = q.Where("batch_no = ?", batchNo)
	}
	if status = strings.TrimSpace(status); status != "" {
		if s, err := strconv.Atoi(status); err == nil {
			q = q.Where("status = ?", s)
		}
	}
	if search = strings.TrimSpace(search); search != "" {
		q = q.Where("card_no LIKE ?", "%"+search+"%")
	}

	// 3. 分页
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	var cards []models.Card
	if err := q.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&cards).Error; err != nil {
		return nil, 0, err
	}

	// 4. 批量查 app 名称、card_package 名称（通过 package_uuid）、used_by_member 对应的 member 用户名
	appUUIDSet := make(map[string]struct{})
	packageUUIDSet := make(map[string]struct{})
	memberUUIDSet := make(map[string]struct{})
	for _, c := range cards {
		if c.AppUUID != "" {
			appUUIDSet[c.AppUUID] = struct{}{}
		}
		if c.PackageUUID != "" {
			packageUUIDSet[c.PackageUUID] = struct{}{}
		}
		if c.UsedByMember != "" {
			memberUUIDSet[c.UsedByMember] = struct{}{}
		}
	}

	appNameMap := make(map[string]string)
	if len(appUUIDSet) > 0 {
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

	pkgNameMap := make(map[string]string)
	if len(packageUUIDSet) > 0 {
		packageUUIDs := make([]string, 0, len(packageUUIDSet))
		for u := range packageUUIDSet {
			packageUUIDs = append(packageUUIDs, u)
		}
		var pkgs []models.CardPackage
		db.Where("uuid IN ?", packageUUIDs).Select("uuid, name").Find(&pkgs)
		for _, p := range pkgs {
			pkgNameMap[p.UUID] = p.Name
		}
	}

	memberNameMap := make(map[string]string)
	if len(memberUUIDSet) > 0 {
		memberUUIDs := make([]string, 0, len(memberUUIDSet))
		for u := range memberUUIDSet {
			memberUUIDs = append(memberUUIDs, u)
		}
		var members []models.Member
		db.Where("uuid IN ?", memberUUIDs).Select("uuid, username").Find(&members)
		for _, m := range members {
			memberNameMap[m.UUID] = m.Username
		}
	}

	// 5. 生成 duration_text 并组装结果
	results := make([]AgentCardListResult, len(cards))
	for i, c := range cards {
		results[i] = AgentCardListResult{
			Card:         c,
			AppName:      appNameMap[c.AppUUID],
			PackageName:  pkgNameMap[c.PackageUUID],
			DurationText: formatCardDurationText(c.Duration),
			UsedByName:   memberNameMap[c.UsedByMember],
		}
	}
	return results, total, nil
}

// ListSubAgentCardRecords 查询下级代理的开卡记录（不含自己）
func ListSubAgentCardRecords(page, limit int, parentID uint, search, appUUID string) ([]AgentCardRecordResult, int64, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, 0, err
	}

	// 1. 收集 parentID 的直接和递归下级代理ID（不含 parentID 自己）
	subAgentIDs := make([]uint, 0)
	collectSubAgentIDs(db, parentID, &subAgentIDs)
	if len(subAgentIDs) == 0 {
		return []AgentCardRecordResult{}, 0, nil
	}

	// 2. 用这些 ID 查 agent_card_records 表
	q := db.Model(&models.AgentCardRecord{}).Where("agent_id IN ?", subAgentIDs)

	// 2.1 按应用过滤
	if appUUID != "" {
		q = q.Where("app_uuid = ?", appUUID)
	}

	// 3. 支持 search（搜索代理账号/卡密UUID）
	if search = strings.TrimSpace(search); search != "" {
		var matchedAgentIDs []uint
		db.Model(&models.Agent{}).
			Where("id IN ? AND username LIKE ?", subAgentIDs, "%"+search+"%").
			Pluck("id", &matchedAgentIDs)
		if len(matchedAgentIDs) > 0 {
			q = q.Where("agent_id IN ? OR card_uuid LIKE ?", matchedAgentIDs, "%"+search+"%")
		} else {
			q = q.Where("card_uuid LIKE ?", "%"+search+"%")
		}
	}

	// 4. 分页
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	var records []models.AgentCardRecord
	if err := q.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&records).Error; err != nil {
		return nil, 0, err
	}

	// 5. 批量查代理用户名和应用名
	agentIDSet := make(map[uint]struct{})
	appUUIDSet := make(map[string]struct{})
	for _, r := range records {
		agentIDSet[r.AgentID] = struct{}{}
		if r.AppUUID != "" {
			appUUIDSet[r.AppUUID] = struct{}{}
		}
	}

	agentMap := make(map[uint]string)
	if len(agentIDSet) > 0 {
		ids := make([]uint, 0, len(agentIDSet))
		for id := range agentIDSet {
			ids = append(ids, id)
		}
		var agents []models.Agent
		db.Where("id IN ?", ids).Select("id, username").Find(&agents)
		for _, a := range agents {
			agentMap[a.ID] = a.Username
		}
	}

	appMap := make(map[string]string)
	if len(appUUIDSet) > 0 {
		appUUIDs := make([]string, 0, len(appUUIDSet))
		for u := range appUUIDSet {
			appUUIDs = append(appUUIDs, u)
		}
		var apps []models.App
		db.Where("uuid IN ?", appUUIDs).Select("uuid, name").Find(&apps)
		for _, a := range apps {
			appMap[a.UUID] = a.Name
		}
	}

	results := make([]AgentCardRecordResult, len(records))
	for i, r := range records {
		results[i] = AgentCardRecordResult{
			AgentCardRecord: r,
			AgentUsername:   agentMap[r.AgentID],
			AppName:         appMap[r.AppUUID],
		}
	}
	return results, total, nil
}

// ============================================================================
// 代理权限
// ============================================================================

// GetAgentPermissions 获取代理权限列表。
func GetAgentPermissions(agentID uint) ([]models.AgentPermission, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}
	var perms []models.AgentPermission
	if err := db.Where("agent_id = ?", agentID).Find(&perms).Error; err != nil {
		return nil, err
	}
	return perms, nil
}

// SaveAgentPermissions 保存代理权限（upsert：不存在则创建，存在则更新）。
func SaveAgentPermissions(agentID uint, permMap map[string]bool) error {
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for key, enabled := range permMap {
			var existing models.AgentPermission
			result := tx.Where("agent_id = ? AND permission_key = ?", agentID, key).First(&existing)
			if result.Error == gorm.ErrRecordNotFound {
				// 新记录：创建
				if err := tx.Create(&models.AgentPermission{
					AgentID:       agentID,
					PermissionKey: key,
					Enabled:       enabled,
				}).Error; err != nil {
					return err
				}
			} else if result.Error != nil {
				return result.Error
			} else {
				// 已存在：更新
				if err := tx.Model(&existing).Update("enabled", enabled).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// HasAgentPermission 检查代理是否有某权限。
func HasAgentPermission(agentID uint, permKey string) bool {
	db, err := database.GetDB()
	if err != nil {
		return false
	}
	var count int64
	db.Model(&models.AgentPermission{}).
		Where("agent_id = ? AND permission_key = ? AND enabled = ?", agentID, permKey, true).
		Count(&count)
	return count > 0
}

// CountSubAgents 统计下级代理数。
func CountSubAgents(agentID uint) (int64, error) {
	db, err := database.GetDB()
	if err != nil {
		return 0, err
	}
	var count int64
	db.Model(&models.Agent{}).Where("parent_id = ?", agentID).Count(&count)
	return count, nil
}

// CountAgentCardRecords 统计代理开卡记录数。
func CountAgentCardRecords(agentID uint) (int64, error) {
	db, err := database.GetDB()
	if err != nil {
		return 0, err
	}
	var count int64
	db.Model(&models.AgentCardRecord{}).Where("agent_id = ?", agentID).Count(&count)
	return count, nil
}

// IsSubAgentOf 检查 childID 是否是 parentID 的直接下级。
func IsSubAgentOf(childID, parentID uint) bool {
	db, err := database.GetDB()
	if err != nil {
		return false
	}
	var count int64
	db.Model(&models.Agent{}).Where("id = ? AND parent_id = ?", childID, parentID).Count(&count)
	return count > 0
}

// ============================================================================
// 代理认证
// ============================================================================

// AgentLoginResult 代理登录结果。
type AgentLoginResult struct {
	Agent      *models.Agent
	Token      string
	ExpiresAt  time.Time
}

// AuthenticateAgent 代理登录验证。
func AuthenticateAgent(username, password string) (*AgentLoginResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, errors.New("账号和密码不能为空")
	}

	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}

	var agent models.Agent
	if err := db.Where("username = ?", username).First(&agent).Error; err != nil {
		return nil, errors.New("账号或密码错误")
	}
	if agent.Status != models.AgentStatusEnabled {
		return nil, errors.New("账号已被禁用")
	}

	if !utils.VerifyPasswordWithSalt(password, agent.PasswordSalt, agent.Password) {
		return nil, errors.New("账号或密码错误")
	}

	return &AgentLoginResult{
		Agent:     &agent,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}, nil
}

// GetAgentByUUID 按UUID查代理。
func GetAgentByUUID(uuid string) (*models.Agent, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}
	var agent models.Agent
	if err := db.Where("uuid = ?", uuid).First(&agent).Error; err != nil {
		return nil, errors.New("代理不存在")
	}
	return &agent, nil
}

// ============================================================================
// 代理开卡（扣费）
// ============================================================================

// AgentCreateCardDeduct 代理开卡时扣除对应应用的余额并记录。
// 返回扣除后的该应用余额。
func AgentCreateCardDeduct(agentID uint, appUUID string, cardPackageID uint, cardUUID string, count int) (float64, error) {
	db, err := database.GetDB()
	if err != nil {
		return 0, err
	}

	var agent models.Agent
	if err := db.First(&agent, agentID).Error; err != nil {
		return 0, errors.New("代理不存在")
	}

	// 查代理的卡密配置
	var cfg models.AgentCardConfig
	if err := db.Where("agent_id = ? AND app_uuid = ? AND card_package_id = ? AND enabled = ?",
		agentID, appUUID, cardPackageID, true).First(&cfg).Error; err != nil {
		return 0, errors.New("未启用该卡密套餐")
	}

	unitPrice := models.EffectiveAgentPrice(cfg.MarketPrice, cfg.AgentPrice, cfg.AgentPriceType)
	totalAmount := unitPrice * float64(count)

	// 检查该应用的余额
	appBal, err := GetAgentAppBalance(agentID, appUUID)
	if err != nil {
		return 0, err
	}
	if appBal < totalAmount {
		return 0, fmt.Errorf("应用余额不足（需要%.2f元，当前余额%.2f元）", totalAmount, appBal)
	}

	var newAppBalance float64
	err = db.Transaction(func(tx *gorm.DB) error {
		bal, err := getOrCreateAgentBalance(tx, agentID, appUUID)
		if err != nil {
			return err
		}
		newAppBalance = bal.Balance - totalAmount
		if err := tx.Model(bal).Update("balance", newAppBalance).Error; err != nil {
			return err
		}
		// 重算总余额
		if _, err := recalcAgentTotalBalance(tx, agentID); err != nil {
			return err
		}
		detail := fmt.Sprintf("代理开卡扣除：套餐%d×%d，单价%.2f", cardPackageID, count, unitPrice)
		record := models.AgentCardRecord{
			AgentID:       agentID,
			AgentUUID:     agent.UUID,
			AppUUID:       appUUID,
			CardUUID:      cardUUID,
			CardPackageID: cardPackageID,
			Amount:        totalAmount,
			Detail:        detail,
		}
		return tx.Create(&record).Error
	})
	if err != nil {
		return 0, err
	}
	return newAppBalance, nil
}

// ============================================================================
// 代理卡密操作（冻结/解冻/删除/导出/制卡/按批次删除）
// ============================================================================

// getAgentCardIDsByCardIDs 校验给定的 card ID 列表是否属于该代理（含下级）。
// 返回属于该代理的 card ID 列表。若传入 ID 无一属于该代理，返回空列表。
func getAgentCardIDsByCardIDs(db *gorm.DB, agentID uint, cardIDs []uint) ([]uint, error) {
	if len(cardIDs) == 0 {
		return nil, nil
	}
	// 收集代理及下级代理 ID
	agentIDs := []uint{agentID}
	collectSubAgentIDs(db, agentID, &agentIDs)

	// 从 agent_card_records 查出属于这些代理的 card_uuid
	var cardUUIDs []string
	if err := db.Model(&models.AgentCardRecord{}).
		Where("agent_id IN ?", agentIDs).
		Distinct("card_uuid").
		Pluck("card_uuid", &cardUUIDs).Error; err != nil {
		return nil, err
	}
	if len(cardUUIDs) == 0 {
		return nil, nil
	}

	// 用 card_uuid 和 card ID 双重过滤，得到属于该代理的 card ID
	var result []uint
	if err := db.Model(&models.Card{}).
		Where("id IN ? AND uuid IN ?", cardIDs, cardUUIDs).
		Pluck("id", &result).Error; err != nil {
		return nil, err
	}
	return result, nil
}

// AgentFreezeCards 代理冻结卡密（仅限属于该代理的卡密）。
func AgentFreezeCards(agentID uint, ids []uint) error {
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	ownedIDs, err := getAgentCardIDsByCardIDs(db, agentID, ids)
	if err != nil {
		return err
	}
	if len(ownedIDs) == 0 {
		return errors.New("没有可操作的卡密")
	}
	return FreezeCards(ownedIDs)
}

// AgentUnfreezeCards 代理解冻卡密（仅限属于该代理的卡密）。
func AgentUnfreezeCards(agentID uint, ids []uint) error {
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	ownedIDs, err := getAgentCardIDsByCardIDs(db, agentID, ids)
	if err != nil {
		return err
	}
	if len(ownedIDs) == 0 {
		return errors.New("没有可操作的卡密")
	}
	return UnfreezeCards(ownedIDs)
}

// AgentDeleteCards 代理删除卡密（仅限属于该代理的卡密）。
func AgentDeleteCards(agentID uint, ids []uint) error {
	db, err := database.GetDB()
	if err != nil {
		return err
	}
	ownedIDs, err := getAgentCardIDsByCardIDs(db, agentID, ids)
	if err != nil {
		return err
	}
	if len(ownedIDs) == 0 {
		return errors.New("没有可操作的卡密")
	}
	return DeleteCards(ownedIDs)
}

// AgentExportCards 代理导出卡密（仅限属于该代理的卡密）。
func AgentExportCards(agentID uint, ids []uint, appUUID, batchNo, status, search string) ([]AgentCardListResult, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}

	// 收集代理及下级代理 ID
	agentIDs := []uint{agentID}
	collectSubAgentIDs(db, agentID, &agentIDs)

	// 获取属于该代理的 card UUID 列表
	var cardUUIDs []string
	if err := db.Model(&models.AgentCardRecord{}).
		Where("agent_id IN ?", agentIDs).
		Distinct("card_uuid").
		Pluck("card_uuid", &cardUUIDs).Error; err != nil {
		return nil, err
	}
	if len(cardUUIDs) == 0 {
		return []AgentCardListResult{}, nil
	}

	q := db.Model(&models.Card{}).Where("uuid IN ?", cardUUIDs)
	if len(ids) > 0 {
		q = q.Where("id IN ?", ids)
	} else {
		if appUUID = strings.TrimSpace(appUUID); appUUID != "" {
			q = q.Where("app_uuid = ?", appUUID)
		}
		if batchNo = strings.TrimSpace(batchNo); batchNo != "" {
			q = q.Where("batch_no = ?", batchNo)
		}
		if status = strings.TrimSpace(status); status != "" {
			if s, err := strconv.Atoi(status); err == nil {
				q = q.Where("status = ?", s)
			}
		}
		if search = strings.TrimSpace(search); search != "" {
			q = q.Where("card_no LIKE ?", "%"+search+"%")
		}
	}

	var cards []models.Card
	if err := q.Order("created_at DESC, id DESC").Find(&cards).Error; err != nil {
		return nil, err
	}

	// 批量查 app 名称、card_package 名称、used_by_member 用户名
	appUUIDSet := make(map[string]struct{})
	packageUUIDSet := make(map[string]struct{})
	memberUUIDSet := make(map[string]struct{})
	for _, c := range cards {
		if c.AppUUID != "" {
			appUUIDSet[c.AppUUID] = struct{}{}
		}
		if c.PackageUUID != "" {
			packageUUIDSet[c.PackageUUID] = struct{}{}
		}
		if c.UsedByMember != "" {
			memberUUIDSet[c.UsedByMember] = struct{}{}
		}
	}

	appNameMap := make(map[string]string)
	if len(appUUIDSet) > 0 {
		uuids := make([]string, 0, len(appUUIDSet))
		for u := range appUUIDSet {
			uuids = append(uuids, u)
		}
		var apps []models.App
		db.Where("uuid IN ?", uuids).Select("uuid, name").Find(&apps)
		for _, a := range apps {
			appNameMap[a.UUID] = a.Name
		}
	}

	pkgNameMap := make(map[string]string)
	if len(packageUUIDSet) > 0 {
		uuids := make([]string, 0, len(packageUUIDSet))
		for u := range packageUUIDSet {
			uuids = append(uuids, u)
		}
		var pkgs []models.CardPackage
		db.Where("uuid IN ?", uuids).Select("uuid, name").Find(&pkgs)
		for _, p := range pkgs {
			pkgNameMap[p.UUID] = p.Name
		}
	}

	memberNameMap := make(map[string]string)
	if len(memberUUIDSet) > 0 {
		uuids := make([]string, 0, len(memberUUIDSet))
		for u := range memberUUIDSet {
			uuids = append(uuids, u)
		}
		var members []models.Member
		db.Where("uuid IN ?", uuids).Select("uuid, username").Find(&members)
		for _, m := range members {
			memberNameMap[m.UUID] = m.Username
		}
	}

	results := make([]AgentCardListResult, len(cards))
	for i, c := range cards {
		results[i] = AgentCardListResult{
			Card:         c,
			AppName:      appNameMap[c.AppUUID],
			PackageName:  pkgNameMap[c.PackageUUID],
			DurationText: formatCardDurationText(c.Duration),
			UsedByName:   memberNameMap[c.UsedByMember],
		}
	}
	return results, nil
}

// AgentEnabledPackageResult 代理可用套餐（含配置信息）。
type AgentEnabledPackageResult struct {
	models.AgentCardConfig
	PackageName     string `json:"package_name"`
	PackageDuration int    `json:"package_duration"`
	PackageUUID     string `json:"package_uuid"`
}

// GetAgentEnabledCardPackages 获取代理已启用的卡密套餐列表（用于制卡下拉）。
func GetAgentEnabledCardPackages(agentID uint, appUUID string) ([]AgentEnabledPackageResult, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, err
	}
	q := db.Model(&models.AgentCardConfig{}).
		Where("agent_id = ? AND enabled = ?", agentID, true)
	if appUUID != "" {
		q = q.Where("app_uuid = ?", appUUID)
	}
	var configs []models.AgentCardConfig
	if err := q.Find(&configs).Error; err != nil {
		return nil, err
	}

	pkgIDs := make([]uint, 0, len(configs))
	for _, c := range configs {
		pkgIDs = append(pkgIDs, c.CardPackageID)
	}
	pkgMap := make(map[uint]models.CardPackage)
	if len(pkgIDs) > 0 {
		var pkgs []models.CardPackage
		db.Where("id IN ?", pkgIDs).Find(&pkgs)
		for _, p := range pkgs {
			pkgMap[p.ID] = p
		}
	}

	results := make([]AgentEnabledPackageResult, 0, len(configs))
	for _, c := range configs {
		pkg := pkgMap[c.CardPackageID]
		results = append(results, AgentEnabledPackageResult{
			AgentCardConfig: c,
			PackageName:     pkg.Name,
			PackageDuration: pkg.Duration,
			PackageUUID:     pkg.UUID,
		})
	}
	return results, nil
}

// AgentBatchCreateCards 代理批量制卡（扣余额 + 生成卡密 + 记录开卡记录）。
func AgentBatchCreateCards(agentID uint, appUUID, prefix string, randomLen, count int, packageUUID, remark string) ([]models.Card, string, error) {
	db, err := database.GetDB()
	if err != nil {
		return nil, "", err
	}

	// 查代理信息
	var agent models.Agent
	if err := db.First(&agent, agentID).Error; err != nil {
		return nil, "", errors.New("代理不存在")
	}

	// 查套餐信息
	var pkg models.CardPackage
	if err := db.Where("uuid = ?", packageUUID).First(&pkg).Error; err != nil {
		return nil, "", errors.New("套餐不存在")
	}

	// 查代理的卡密配置（必须已启用）
	var cfg models.AgentCardConfig
	if err := db.Where("agent_id = ? AND app_uuid = ? AND card_package_id = ? AND enabled = ?",
		agentID, appUUID, pkg.ID, true).First(&cfg).Error; err != nil {
		return nil, "", errors.New("未启用该卡密套餐")
	}

	// 计算总价
	unitPrice := models.EffectiveAgentPrice(cfg.MarketPrice, cfg.AgentPrice, cfg.AgentPriceType)
	totalAmount := unitPrice * float64(count)

	// 检查该应用的余额
	appBal, err := GetAgentAppBalance(agentID, appUUID)
	if err != nil {
		return nil, "", err
	}
	if appBal < totalAmount {
		return nil, "", fmt.Errorf("应用余额不足（需要%.2f元，当前余额%.2f元）", totalAmount, appBal)
	}

	// 生成卡密
	cards, batchNo, err := BatchCreateCards(appUUID, prefix, randomLen, count, packageUUID, remark)
	if err != nil {
		return nil, "", err
	}

	// 扣对应应用余额 + 记录开卡记录
	err = db.Transaction(func(tx *gorm.DB) error {
		bal, err := getOrCreateAgentBalance(tx, agentID, appUUID)
		if err != nil {
			return err
		}
		newAppBalance := bal.Balance - totalAmount
		if err := tx.Model(bal).Update("balance", newAppBalance).Error; err != nil {
			return err
		}
		// 重算总余额
		if _, err := recalcAgentTotalBalance(tx, agentID); err != nil {
			return err
		}
		// 为每张卡创建开卡记录
		for _, card := range cards {
			detail := fmt.Sprintf("代理开卡扣除：套餐%s×1，单价%.2f", pkg.Name, unitPrice)
			record := models.AgentCardRecord{
				AgentID:       agentID,
				AgentUUID:     agent.UUID,
				AppUUID:       appUUID,
				CardUUID:      card.UUID,
				CardPackageID: pkg.ID,
				Amount:        unitPrice,
				Detail:        detail,
			}
			if err := tx.Create(&record).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, "", err
	}

	return cards, batchNo, nil
}

// AgentDeleteCardsByBatch 代理按批次删除卡密（仅限属于该代理应用的卡密）。
func AgentDeleteCardsByBatch(agentID uint, appUUID, batchNo string) (int64, error) {
	db, err := database.GetDB()
	if err != nil {
		return 0, err
	}

	// 校验该应用属于代理的授权应用
	agentIDs := []uint{agentID}
	collectSubAgentIDs(db, agentID, &agentIDs)

	var cardUUIDs []string
	if err := db.Model(&models.AgentCardRecord{}).
		Where("agent_id IN ? AND app_uuid = ?", agentIDs, appUUID).
		Distinct("card_uuid").
		Pluck("card_uuid", &cardUUIDs).Error; err != nil {
		return 0, err
	}
	if len(cardUUIDs) == 0 {
		return 0, errors.New("该应用下没有可操作的卡密")
	}

	res := db.Where("app_uuid = ? AND batch_no = ? AND uuid IN ?", appUUID, batchNo, cardUUIDs).Delete(&models.Card{})
	return res.RowsAffected, res.Error
}
