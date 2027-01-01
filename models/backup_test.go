package models

import (
	"os"

	"gopkg.in/check.v1"
)

// TestBackupNow 验证 VACUUM INTO 快照可生成且轮转正常
func (s *ModelsSuite) TestBackupNow(c *check.C) {
	path, err := BackupNow("testrun")
	c.Assert(err, check.Equals, nil)
	defer os.Remove(path)
	info, err := os.Stat(path)
	c.Assert(err, check.Equals, nil)
	c.Assert(info.Size() > 1000, check.Equals, true,
		check.Commentf("备份文件异常地小"))

	// 再备份一次（同名先删再生成，幂等）
	path2, err := BackupNow("testrun")
	c.Assert(err, check.Equals, nil)
	defer os.Remove(path2)

	// 轮转：伪造 20 个旧备份文件，保留数应回落到 backupKeep
	dir := backupDir()
	for i := 0; i < 20; i++ {
		name := dir + "/gophish-200001" + string(rune('0'+i%10)) + "0.db"
		if i < 10 {
			name = dir + "/gophish-2000010" + string(rune('0'+i)) + ".db"
		}
		os.WriteFile(name, []byte("x"), 0o600)
		defer os.Remove(name)
	}
	rotateBackups(dir)
	entries, _ := os.ReadDir(dir)
	kept := 0
	for _, e := range entries {
		if len(e.Name()) > len("gophish-20000100.db")-1 {
			kept++
		}
	}
	c.Assert(kept <= backupKeep, check.Equals, true,
		check.Commentf("轮转后备份数应不超过保留数"))
}
