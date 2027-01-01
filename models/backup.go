package models

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gophish/gophish/logger"
)

// 内置定时备份：每日低峰（本地时间 03:30）用 SQLite VACUUM INTO 导出一致快照，
// 按保留策略轮转。备份目录 backups/（与库文件同级），文件名 gophish-YYYYMMDD.db。
// 纯本地操作、不依赖外部命令，适配内网离线部署；VACUUM INTO 是官方推荐的
// 在线备份方式（对运行中的库直接 cp 文件有 WAL 半写风险）。

const (
	backupTickInterval = 10 * time.Minute // 检查周期：到点后首个 tick 触发
	backupHour         = 3
	backupMinute       = 30
	backupKeep         = 14 // 保留最近 14 份（两周）
	backupDirName      = "backups"
)

var (
	lastBackupDate string
	backupStarted  bool
)

// StartDailyBackup 启动每日备份循环（幂等：重复调用不会产生多个循环）。
func StartDailyBackup() {
	if backupStarted {
		return
	}
	backupStarted = true
	go runBackupLoop()
}

func runBackupLoop() {
	for t := range time.Tick(backupTickInterval) {
		doBackup(t)
	}
}

// doBackup 在到点时执行备份；同一天只备份一次。
func doBackup(t time.Time) {
	if t.Hour() != backupHour || t.Minute() != backupMinute {
		return
	}
	today := t.Format("20060102")
	if today == lastBackupDate {
		return
	}
	lastBackupDate = today

	if _, err := BackupNow(today); err != nil {
		logger.Errorf("数据库备份失败: %v", err)
		return
	}
}

// BackupNow 立即执行一次备份（返回备份文件路径）。
// dateTag 形如 20261120；同名备份存在时先删除（VACUUM INTO 不覆盖已有文件）。
func BackupNow(dateTag string) (string, error) {
	dir := backupDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("创建备份目录失败: %w", err)
	}
	target := filepath.Join(dir, fmt.Sprintf("gophish-%s.db", dateTag))
	_ = os.Remove(target) // VACUUM INTO 要求目标不存在

	safe := strings.ReplaceAll(target, "'", "''")
	if err := db.Exec(fmt.Sprintf("VACUUM INTO '%s'", safe)).Error; err != nil {
		return "", fmt.Errorf("VACUUM INTO 失败: %w", err)
	}
	logger.Infof("数据库已备份: %s", target)
	rotateBackups(dir)
	return target, nil
}

// backupDir 推导备份目录：与当前数据库文件同级。
func backupDir() string {
	dbPath := ""
	if conf != nil {
		dbPath = conf.DBPath
	}
	if dbPath == "" || dbPath == ":memory:" || strings.Contains(dbPath, "mode=") {
		return backupDirName
	}
	return filepath.Join(filepath.Dir(dbPath), backupDirName)
}

// rotateBackups 只保留最近 backupKeep 份。
func rotateBackups(dir string) {
	entries, err := filepath.Glob(filepath.Join(dir, "gophish-*.db"))
	if err != nil || len(entries) <= backupKeep {
		return
	}
	sort.Strings(entries) // 文件名含日期，字典序即时间序
	for _, old := range entries[:len(entries)-backupKeep] {
		if err := os.Remove(old); err == nil {
			logger.Infof("已轮转删除旧备份: %s", old)
		}
	}
}
