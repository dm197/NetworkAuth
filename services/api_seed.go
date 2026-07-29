package services

import (
	"NetworkAuth/database"
	"NetworkAuth/models"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// EnsureGlobalAPIs 确保全局接口参考表存在 25 条记录（app_uuid="0"）。
// 幂等：已存在的 api_type 跳过；启动时自动清理重复记录。
func EnsureGlobalAPIs() {
	db, err := database.GetDB()
	if err != nil {
		return
	}

	// 去重：每个 api_type 只保留 id 最小的一条，删除其余重复记录
	dedupRes := db.Where("id NOT IN (?)",
		db.Model(&models.API{}).
			Select("MIN(id)").
			Where("app_uuid = ?", "0").
			Group("api_type"),
	).Where("app_uuid = ?", "0").Delete(&models.API{})
	if dedupRes.Error == nil && dedupRes.RowsAffected > 0 {
		logrus.Infof("接口去重：移除 %d 条重复的全局接口记录", dedupRes.RowsAffected)
	}

	var existing []int
	db.Model(&models.API{}).Where("app_uuid = ?", "0").Pluck("api_type", &existing)
	have := make(map[int]struct{}, len(existing))
	for _, t := range existing {
		have[t] = struct{}{}
	}

	types := models.GetDefaultAPITypes()
	created := 0
	for _, t := range types {
		if _, ok := have[t]; ok {
			continue
		}
		api := models.API{
			APIType:         t,
			AppUUID:         "0",
			Status:          1,
			SubmitAlgorithm: models.AlgorithmNone,
			ReturnAlgorithm: models.AlgorithmNone,
		}
		if err := db.Create(&api).Error; err == nil {
			created++
		}
	}
	if created > 0 {
		logrus.Infof("全局接口补齐：新增 %d 条接口参考记录", created)
	}

	// 清理旧的按应用创建的接口记录
	res := db.Where("app_uuid != ?", "0").Delete(&models.API{})
	if res.Error == nil && res.RowsAffected > 0 {
		logrus.Infof("接口清理：移除 %d 条旧的按应用接口记录", res.RowsAffected)
	}

	purgeLegacyRebindAPI(db)
}

func purgeLegacyRebindAPI(db *gorm.DB) {
	res := db.Where("api_type = ?", models.LegacyAPITypeIPChangeBind).Delete(&models.API{})
	if res.Error == nil && res.RowsAffected > 0 {
		logrus.Infof("接口清理：移除 %d 条历史 IP转绑(52) 记录", res.RowsAffected)
	}
}
