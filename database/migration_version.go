package database

import (
	"NetworkAuth/models"
	"strconv"

	"github.com/sirupsen/logrus"
)

const migrationVersionKey = "db_migration_version"

func GetCurrentMigrationVersion() int {
	db, err := GetDB()
	if err != nil {
		return 0
	}
	var setting models.Settings
	if err := db.Where("name = ?", migrationVersionKey).First(&setting).Error; err != nil {
		return 0
	}
	version, _ := strconv.Atoi(setting.Value)
	return version
}

func SetMigrationVersion(version int) {
	db, err := GetDB()
	if err != nil {
		return
	}
	var setting models.Settings
	result := db.Where("name = ?", migrationVersionKey).First(&setting)
	if result.Error != nil {
		// 创建
		setting.Name = migrationVersionKey
		setting.Value = strconv.Itoa(version)
		setting.Description = "数据库迁移版本号"
		db.Create(&setting)
	} else {
		// 更新
		setting.Value = strconv.Itoa(version)
		db.Save(&setting)
	}
	logrus.WithField("version", version).Info("数据库迁移版本已更新")
}

func GetMigrationInfo() map[string]interface{} {
	return map[string]interface{}{
		"current_version": GetCurrentMigrationVersion(),
	}
}
