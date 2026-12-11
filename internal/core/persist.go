package core

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

// loadJSONFile 从 path 读取 JSON;文件不存在返回 (false, nil)。
// 损坏时把原文件重命名为 .corrupt 并返回错误,由调用方使用默认值。
func loadJSONFile(path string, dest any) (exists bool, err error) {
	if path == "" {
		return false, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(data, dest); err != nil {
		corrupt := path + ".corrupt"
		_ = os.Rename(path, corrupt)
		return false, err
	}
	return true, nil
}

// saveJSONFile 写入 JSON(临时文件 + 原子重命名);失败只记日志。
func saveJSONFile(path string, v any) {
	if path == "" {
		return
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Printf("core: 序列化失败 %s: %v", path, err)
		return
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("core: 创建目录失败 %s: %v", dir, err)
		return
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		log.Printf("core: 创建临时文件失败 %s: %v", path, err)
		return
	}
	tmpPath := tmp.Name()
	ok := false
	defer func() {
		tmp.Close()
		if !ok {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		log.Printf("core: 写入失败 %s: %v", path, err)
		return
	}
	if err := tmp.Sync(); err != nil {
		log.Printf("core: 同步失败 %s: %v", path, err)
		return
	}
	if err := tmp.Close(); err != nil {
		log.Printf("core: 关闭失败 %s: %v", path, err)
		return
	}
	ok = true
	if err := os.Rename(tmpPath, path); err != nil {
		log.Printf("core: 重命名失败 %s: %v", path, err)
	}
}
