package admin

import (
	"NetworkAuth/controllers"
	"NetworkAuth/database"
	"NetworkAuth/services"
	"NetworkAuth/utils"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

var backupBaseController = controllers.NewBaseController()

// recordBackupLog 记录备份相关操作日志
func recordBackupLog(c *gin.Context, action, details string) {
	operator := c.GetString("admin_username")
	if operator == "" {
		operator = "unknown"
	}
	services.RecordOperationLog(action, operator, c.GetString("admin_uuid"), details)
}

// getDBPath 获取数据库文件的完整路径
func getDBPath() string {
	dbPath := viper.GetString("database.sqlite.path")
	if dbPath == "" {
		dbPath = "database.db"
	}
	rootDir := getBackupRootDir()
	if !filepath.IsAbs(dbPath) {
		dbPath = filepath.Join(rootDir, dbPath)
	}
	return dbPath
}

// copyFile 复制文件
func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()
	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()
	_, err = io.Copy(dstFile, srcFile)
	return err
}

// BackupHandler 创建数据库备份
func BackupHandler(c *gin.Context) {
	dbType := viper.GetString("database.type")
	if dbType == "" {
		dbType = "sqlite"
	}
	if dbType != "sqlite" {
		backupBaseController.HandleValidationError(c, "备份功能目前仅支持SQLite数据库")
		return
	}

	dbPath := getDBPath()
	rootDir := getBackupRootDir()

	// 关键：执行 WAL checkpoint，将 WAL 日志中的数据写回主数据库文件
	// 否则只复制 .db 文件会丢失最近写入的数据
	if err := database.CheckpointWAL(); err != nil {
		logrus.WithError(err).Warn("WAL checkpoint 失败，备份可能不包含最新数据")
	}

	// 创建备份目录
	backupDir := filepath.Join(rootDir, "backups")
	os.MkdirAll(backupDir, 0755)

	// 备份文件名带时间戳
	backupName := "backup_" + time.Now().Format("20060102_150405") + ".db.bak"
	dstPath := filepath.Join(backupDir, backupName)

	// 复制数据库主文件
	if err := copyFile(dbPath, dstPath); err != nil {
		backupBaseController.HandleInternalError(c, "复制数据库文件失败", err)
		return
	}

	// 同时备份 WAL 文件（如果存在），确保数据完整
	walPath := dbPath + "-wal"
	if _, err := os.Stat(walPath); err == nil {
		walDst := dstPath + "-wal"
		if err := copyFile(walPath, walDst); err != nil {
			logrus.WithError(err).Warn("备份 WAL 文件失败")
		}
	}

	// 同时备份 SHM 文件（如果存在）
	shmPath := dbPath + "-shm"
	if _, err := os.Stat(shmPath); err == nil {
		shmDst := dstPath + "-shm"
		if err := copyFile(shmPath, shmDst); err != nil {
			logrus.WithError(err).Warn("备份 SHM 文件失败")
		}
	}

	recordBackupLog(c, "数据库备份", backupName)
	backupBaseController.HandleSuccess(c, "备份成功", gin.H{
		"filename": backupName,
		"size":     getFileSize(dstPath),
	})
}

// BackupListHandler 列出所有备份文件
func BackupListHandler(c *gin.Context) {
	backupDir := filepath.Join(getBackupRootDir(), "backups")
	files, err := os.ReadDir(backupDir)
	if err != nil {
		backupBaseController.HandleSuccess(c, "ok", gin.H{"list": []interface{}{}})
		return
	}
	list := make([]gin.H, 0)
	for _, f := range files {
		// 只显示主备份文件，不显示 -wal/-shm 辅助文件
		name := f.Name()
		if filepath.Ext(name) == ".bak" && !containsSuffix(name, "-wal") && !containsSuffix(name, "-shm") {
			info, _ := f.Info()
			list = append(list, gin.H{
				"filename":  name,
				"size":      info.Size(),
				"createdAt": info.ModTime().Format("2006-01-02 15:04:05"),
			})
		}
	}
	backupBaseController.HandleSuccess(c, "ok", gin.H{"list": list})
}

// containsSuffix 检查文件名是否包含指定后缀
func containsSuffix(name, suffix string) bool {
	return len(name) > len(suffix) && name[len(name)-len(suffix):] == suffix
}

// BackupDownloadHandler 下载备份文件
func BackupDownloadHandler(c *gin.Context) {
	filename := c.Query("filename")
	if filename == "" {
		backupBaseController.HandleValidationError(c, "缺少文件名")
		return
	}
	// 防止路径遍历
	filename = filepath.Base(filename)
	backupDir := filepath.Join(getBackupRootDir(), "backups")
	filePath := filepath.Join(backupDir, filename)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		backupBaseController.HandleValidationError(c, "备份文件不存在")
		return
	}
	recordBackupLog(c, "下载备份", filename)
	c.FileAttachment(filePath, filename)
}

// RestoreHandler 从备份文件恢复数据库
func RestoreHandler(c *gin.Context) {
	dbType := viper.GetString("database.type")
	if dbType == "" {
		dbType = "sqlite"
	}
	if dbType != "sqlite" {
		backupBaseController.HandleValidationError(c, "恢复功能目前仅支持SQLite数据库")
		return
	}
	var req struct {
		Filename string `json:"filename"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		backupBaseController.HandleValidationError(c, "请求参数错误")
		return
	}
	filename := req.Filename
	if filename == "" {
		backupBaseController.HandleValidationError(c, "缺少备份文件名")
		return
	}
	filename = filepath.Base(filename)
	rootDir := getBackupRootDir()
	backupPath := filepath.Join(rootDir, "backups", filename)
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		backupBaseController.HandleValidationError(c, "备份文件不存在")
		return
	}

	dbPath := getDBPath()

	// 关键：先关闭数据库连接，释放文件锁
	// 否则 Windows 上文件被占用无法覆盖，且 WAL 数据可能未刷盘
	database.CheckpointWAL() // 尽力将数据刷盘
	database.CloseDB()
	// 短暂等待确保操作系统释放文件锁（Windows 上尤其需要）
	time.Sleep(200 * time.Millisecond)

	// 先备份当前数据库（安全网：恢复失败时可以回退）
	currentBackup := dbPath + ".before_restore"
	os.Remove(currentBackup) // 清理可能残留的旧备份
	if err := os.Rename(dbPath, currentBackup); err != nil {
		// 重命名失败说明文件可能仍被占用，尝试重新连接数据库后报错
		database.ReInit()
		backupBaseController.HandleInternalError(c, "无法移动当前数据库文件，可能被占用", err)
		return
	}

	// 同时备份当前 WAL/SHM 文件（仅在文件存在时操作）
	currentWalBackup := dbPath + "-wal.before_restore"
	currentShmBackup := dbPath + "-shm.before_restore"
	if _, err := os.Stat(dbPath + "-wal"); err == nil {
		os.Rename(dbPath+"-wal", currentWalBackup)
	} else {
		os.Remove(currentWalBackup)
	}
	if _, err := os.Stat(dbPath + "-shm"); err == nil {
		os.Rename(dbPath+"-shm", currentShmBackup)
	} else {
		os.Remove(currentShmBackup)
	}

	// 恢复：复制备份文件到数据库路径
	if err := copyFile(backupPath, dbPath); err != nil {
		// 恢复失败，回退到原始数据库
		os.Rename(currentBackup, dbPath)
		if _, statErr := os.Stat(currentWalBackup); statErr == nil {
			os.Rename(currentWalBackup, dbPath+"-wal")
		}
		if _, statErr := os.Stat(currentShmBackup); statErr == nil {
			os.Rename(currentShmBackup, dbPath+"-shm")
		}
		// 回退后重新连接数据库
		database.ReInit()
		backupBaseController.HandleInternalError(c, "恢复数据失败", err)
		return
	}

	// 恢复 WAL 文件（如果备份时存在）
	backupWalPath := backupPath + "-wal"
	if _, err := os.Stat(backupWalPath); err == nil {
		copyFile(backupWalPath, dbPath+"-wal")
	} else {
		// 备份没有 WAL 文件，确保恢复后没有残留的 WAL
		os.Remove(dbPath + "-wal")
		os.Remove(dbPath + "-shm")
	}

	// 恢复 SHM 文件（如果备份时存在）
	backupShmPath := backupPath + "-shm"
	if _, err := os.Stat(backupShmPath); err == nil {
		copyFile(backupShmPath, dbPath+"-shm")
	}

	// 清理 before_restore 临时文件
	os.Remove(currentBackup)
	os.Remove(currentWalBackup)
	os.Remove(currentShmBackup)

	// 关键：重新连接数据库，否则后续所有数据库操作都会失败
	if _, err := database.ReInit(); err != nil {
		logrus.WithError(err).Error("恢复后重新连接数据库失败，请手动重启服务")
		backupBaseController.HandleSuccess(c, "文件恢复成功，但数据库重新连接失败，请手动重启服务", nil)
		return
	}

	// 重新连接成功后记录操作日志
	recordBackupLog(c, "数据库恢复", filename)
	backupBaseController.HandleSuccess(c, "恢复成功", nil)
}

// BackupDeleteHandler 删除备份文件
func BackupDeleteHandler(c *gin.Context) {
	var req struct {
		Filename string `json:"filename"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		backupBaseController.HandleValidationError(c, "请求参数错误")
		return
	}
	filename := req.Filename
	if filename == "" {
		backupBaseController.HandleValidationError(c, "缺少文件名")
		return
	}
	filename = filepath.Base(filename)
	backupDir := filepath.Join(getBackupRootDir(), "backups")
	filePath := filepath.Join(backupDir, filename)
	if err := os.Remove(filePath); err != nil {
		backupBaseController.HandleValidationError(c, "删除失败")
		return
	}
	// 同时删除关联的 WAL/SHM 文件
	os.Remove(filePath + "-wal")
	os.Remove(filePath + "-shm")
	recordBackupLog(c, "删除备份", filename)
	backupBaseController.HandleSuccess(c, "删除成功", nil)
}

func getBackupRootDir() string {
	// 优先使用配置中的路径
	return utils.GetRootDir()
}

func getFileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}
