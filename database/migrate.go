package database

import (
	"NetworkAuth/models"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/sirupsen/logrus"
)

// AutoMigrate 自动迁移数据库模型
// - 会确保必要的数据表结构存在
// - 不会破坏已有数据
func AutoMigrate() error {
	db, err := GetDB()
	if err != nil {
		return err
	}
	// 启用 WAL 模式提升并发读写性能
	db.Exec("PRAGMA journal_mode=WAL")
	db.Exec("PRAGMA busy_timeout=5000")
	db.Exec("PRAGMA synchronous=NORMAL")
	if err := db.AutoMigrate(AllModels()...); err != nil {
		logrus.WithError(err).Error("AutoMigrate 执行失败")
		return err
	}
	logrus.Info("AutoMigrate 执行完成")
	SetMigrationVersion(GetCurrentMigrationVersion() + 1)

	// 修复历史数据：确保顶级代理（parent_id=0）拥有全部权限
	if err := EnsureTopAgentPermissions(); err != nil {
		logrus.WithError(err).Warn("EnsureTopAgentPermissions 执行失败")
	}
	// 修复历史数据：通过卡密开卡记录回填 member.agent_id
	if err := BackfillMemberAgentID(); err != nil {
		logrus.WithError(err).Warn("BackfillMemberAgentID 执行失败")
	}
	// 修复历史数据：补全代理树形排序路径 sort_path
	if err := BackfillAgentSortPath(); err != nil {
		logrus.WithError(err).Warn("BackfillAgentSortPath 执行失败")
	}
	// 修复历史数据：将旧版分散的 api_type 编号迁移到连续的 1-25
	if err := RenumberAPITypes(); err != nil {
		logrus.WithError(err).Warn("RenumberAPITypes 执行失败")
	}
	// 修复历史数据：为现有应用生成缺失的加密密钥
	if err := BackfillAppKeys(); err != nil {
		logrus.WithError(err).Warn("BackfillAppKeys 执行失败")
	}
	return nil
}

// EnsureTopAgentPermissions 确保顶级代理（管理员直接创建，parent_id=0）拥有全部权限。
// 用于修复历史数据：旧版创建代理时所有权限默认关闭，导致顶级代理无法操作。
func EnsureTopAgentPermissions() error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	// 查找所有顶级代理
	var topAgentIDs []uint
	if err := db.Model(&models.Agent{}).
		Where("parent_id = 0").
		Pluck("id", &topAgentIDs).Error; err != nil {
		return err
	}
	if len(topAgentIDs) == 0 {
		return nil
	}

	// 为这些顶级代理批量启用所有权限
	allPerms := models.AllAgentPermissions()
	for _, agentID := range topAgentIDs {
		for _, p := range allPerms {
			// upsert：不存在则创建（启用），存在则更新为启用
			var existing models.AgentPermission
			result := db.Where("agent_id = ? AND permission_key = ?", agentID, p.Key).First(&existing)
			if result.Error != nil {
				// 不存在，创建
				db.Create(&models.AgentPermission{
					AgentID:       agentID,
					PermissionKey: p.Key,
					Enabled:       true,
				})
			} else if !existing.Enabled {
				// 存在但未启用，更新为启用
				db.Model(&existing).Update("enabled", true)
			}
		}
	}
	logrus.Infof("EnsureTopAgentPermissions: 已为 %d 个顶级代理启用全部权限", len(topAgentIDs))
	return nil
}

// BackfillMemberAgentID 修复历史数据：通过卡密开卡记录回填 member.agent_id。
// 卡密账号（type=1）通过 card_uuid 关联 AgentCardRecord 找到归属代理。
// 已有 agent_id 的不重复处理；找不到记录的保持 0（管理员/无代理归属）。
func BackfillMemberAgentID() error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	// 检查 members 表是否有 agent_id 列（全新库 AutoMigrate 后已有）
	if !db.Migrator().HasColumn(&models.Member{}, "agent_id") {
		return nil
	}

	// 查找所有 agent_id=0 的卡密账号
	var members []models.Member
	if err := db.Where("agent_id = 0 AND type = ? AND card_uuid != ''", 1).Find(&members).Error; err != nil {
		return err
	}
	if len(members) == 0 {
		return nil
	}

	updated := 0
	for _, m := range members {
		// 通过 card_uuid 查找开卡记录，取最近一条的 agent_id
		var rec models.AgentCardRecord
		if err := db.Where("card_uuid = ?", m.CardUUID).Order("id DESC").First(&rec).Error; err != nil {
			continue
		}
		if rec.AgentID > 0 {
			db.Model(&models.Member{}).Where("id = ?", m.ID).Update("agent_id", rec.AgentID)
			updated++
		}
	}
	logrus.Infof("BackfillMemberAgentID: 已回填 %d 个卡密账号的 agent_id", updated)
	return nil
}

// BackfillAgentSortPath 修复历史数据：为所有 sort_path 为空的代理补全树形排序路径。
// 按 level 从小到大逐层处理，确保父级 sort_path 先于子级生成。
func BackfillAgentSortPath() error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	// 检查 agents 表是否有 sort_path 列（全新库 AutoMigrate 后已有）
	if !db.Migrator().HasColumn(&models.Agent{}, "sort_path") {
		return nil
	}

	// 统计需要处理的数量
	var needFix int64
	if err := db.Model(&models.Agent{}).Where("sort_path = '' OR sort_path IS NULL OR sort_path = '/'").Count(&needFix).Error; err != nil {
		return err
	}
	if needFix == 0 {
		return nil
	}

	// 按 level 从小到大逐层处理
	var maxLevel int
	if err := db.Model(&models.Agent{}).Select("COALESCE(MAX(level), 1)").Scan(&maxLevel).Error; err != nil {
		return err
	}

	updated := 0
	for lv := 1; lv <= maxLevel; lv++ {
		var agents []models.Agent
		if err := db.Where("level = ? AND (sort_path = '' OR sort_path IS NULL OR sort_path = '/')", lv).Find(&agents).Error; err != nil {
			return err
		}
		for _, a := range agents {
			var path string
			if a.ParentID == 0 {
				path = fmt.Sprintf("/%d/", a.ID)
			} else {
				var parent models.Agent
				if err := db.Select("sort_path").First(&parent, a.ParentID).Error; err != nil {
					path = fmt.Sprintf("/%d/", a.ID)
				} else if parent.SortPath == "" || parent.SortPath == "/" {
					// 父级也没路径（不应该，但防御性处理）
					path = fmt.Sprintf("/%d/", a.ID)
				} else {
					path = fmt.Sprintf("%s%d/", parent.SortPath, a.ID)
				}
			}
			if err := db.Model(&a).Update("sort_path", path).Error; err != nil {
				logrus.WithError(err).Warnf("BackfillAgentSortPath: 更新代理 %d 失败", a.ID)
				continue
			}
			updated++
		}
	}
	logrus.Infof("BackfillAgentSortPath: 已补全 %d 个代理的 sort_path", updated)
	return nil
}

// NormalizeUpdateStrategy 一次性把旧版「强制更新(force_update) + 更新方式(download_type: 自动/手动)」
// 规整为合并后的新三态 download_type（0不启用/1强制/2自由），随后删除已废弃的 force_update 列：
//   - 启用更新(download_type<>0)且原为强制 → download_type=1（强制）
//   - 启用更新且原非强制 → download_type=2（自由）
//   - download_type=0 保持不启用
// 幂等：force_update 列不存在（新库或已迁移过）时直接跳过。
func NormalizeUpdateStrategy() error {
	db, err := GetDB()
	if err != nil {
		return err
	}
	m := db.Migrator()
	// 列已不存在（全新库或已迁移过）→ 无需处理
	if !m.HasColumn(&models.App{}, "force_update") {
		return nil
	}
	// 按旧 force_update 把已启用更新的应用映射到新方式（WHERE/SET 直接用列名，不依赖模型字段）
	if err := db.Model(&models.App{}).
		Where("download_type <> ? AND force_update = 1", models.DownloadTypeDisabled).
		Update("download_type", models.DownloadTypeForce).Error; err != nil {
		return err
	}
	if err := db.Model(&models.App{}).
		Where("download_type <> ? AND force_update = 0", models.DownloadTypeDisabled).
		Update("download_type", models.DownloadTypeFree).Error; err != nil {
		return err
	}
	// 删除废弃列（modernc/sqlite 支持 ALTER TABLE DROP COLUMN）
	return db.Exec("ALTER TABLE apps DROP COLUMN force_update").Error
}

// RenumberAPITypes 将旧版分散的 api_type 编号（1,2,3,4,10,20...62）迁移到连续的 1-25。
// 使用设置表标记确保只执行一次，避免旧编号 10-25 与新编号重叠导致重复迁移。
func RenumberAPITypes() error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	// 检查是否已执行过迁移（一次性迁移，防止重复执行）
	var setting models.Settings
	if err := db.Where("name = ?", "api_renumber_done").First(&setting).Error; err == nil {
		if setting.Value == "1" {
			return nil // 已迁移完成，跳过
		}
	}

	// 只迁移不与 1-25 重叠的旧编号（26,30,40,41,42,43,44,45,50,51,54,60,61,62）
	// 旧编号 10-25 与新编号 10-25 重叠，无法区分，但新安装的系统只会创建 1-25，
	// 不会创建 26+ 的记录，因此只迁移 26 以上的编号即可覆盖所有旧系统数据。
	result := db.Exec(`UPDATE apis SET api_type = CASE api_type
		WHEN 26 THEN 12
		WHEN 30 THEN 13
		WHEN 40 THEN 14
		WHEN 41 THEN 15
		WHEN 42 THEN 16
		WHEN 43 THEN 17
		WHEN 44 THEN 18
		WHEN 45 THEN 19
		WHEN 50 THEN 20
		WHEN 51 THEN 21
		WHEN 54 THEN 22
		WHEN 60 THEN 23
		WHEN 61 THEN 24
		WHEN 62 THEN 25
		ELSE api_type
	END
	WHERE api_type IN (26,30,40,41,42,43,44,45,50,51,54,60,61,62)`)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected > 0 {
		logrus.Infof("RenumberAPITypes: 已迁移 %d 条接口记录的 api_type 编号", result.RowsAffected)
	}

	// 标记迁移完成，后续启动不再执行
	var renumberSetting models.Settings
	if err := db.Where("name = ?", "api_renumber_done").First(&renumberSetting).Error; err != nil {
		// 不存在则创建
		db.Create(&models.Settings{Name: "api_renumber_done", Value: "1"})
	} else {
		// 已存在则更新
		db.Model(&renumberSetting).Update("value", "1")
	}

	return nil
}

// BackfillAppKeys 为现有应用生成缺失的加密密钥（key_aes / key_chacha20）。
// 幂等：已有密钥的应用不重复生成。
func BackfillAppKeys() error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	var apps []models.App
	db.Where("key_aes = ? OR key_aes IS NULL", "").Find(&apps)
	for _, app := range apps {
		updates := map[string]interface{}{}
		if app.KeyAES == "" {
			aesBytes := make([]byte, 32)
			rand.Read(aesBytes)
			updates["key_aes"] = strings.ToLower(hex.EncodeToString(aesBytes))
		}
		if app.KeyChaCha20 == "" {
			chachaBytes := make([]byte, 32)
			rand.Read(chachaBytes)
			updates["key_chacha20"] = strings.ToLower(hex.EncodeToString(chachaBytes))
		}
		if len(updates) > 0 {
			db.Model(&app).Updates(updates)
		}
	}
	return nil
}

// AllModels 返回参与迁移与结构整理的全部模型清单。
// AutoMigrate 与 db tidy 维护命令共用此清单，避免两处各维护一份导致遗漏。
func AllModels() []any {
	return []any{
		&models.Settings{},
		&models.PortalNavigation{},
		&models.OperationLog{},
		&models.LoginLog{},
		&models.User{},
		&models.App{},
		&models.API{},
		&models.Variable{},
		&models.Function{},
		&models.RefreshToken{},
		&models.ApiKey{},
		&models.CardPackage{},
		&models.Card{},
		&models.Member{},
		&models.Binding{},
		&models.MemberSession{},
		&models.MemberLog{},
		&models.Blacklist{},
		// 代理相关
		&models.Agent{},
		&models.AgentCardConfig{},
		&models.AgentRechargeRecord{},
		&models.AgentCardRecord{},
		&models.AgentPermission{},
		&models.AgentBalance{},
	}
}
