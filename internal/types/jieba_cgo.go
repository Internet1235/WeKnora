//go:build cgo

package types

import (
	"os"
	"path/filepath"

	"github.com/yanyiwu/gojieba"
)

// Jieba is a global instance of Chinese text segmentation tool.
var Jieba = newJieba()

func newJieba() *gojieba.Jieba {
	dictDir := os.Getenv("JIEBA_DICT_DIR")
	if dictDir == "" {
		if exe, err := os.Executable(); err == nil {
			dictDir = bundledJiebaDir(exe)
		}
	}
	if dictDir == "" {
		return gojieba.NewJieba() // Source builds use the module's dictionaries.
	}
	return gojieba.NewJieba(
		filepath.Join(dictDir, "jieba.dict.utf8"),
		filepath.Join(dictDir, "hmm_model.utf8"),
		filepath.Join(dictDir, "user.dict.utf8"),
		filepath.Join(dictDir, "idf.utf8"),
		filepath.Join(dictDir, "stop_words.utf8"),
	)
}

func bundledJiebaDir(exe string) string {
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	dir := filepath.Dir(exe)
	if filepath.Base(dir) == "MacOS" && filepath.Base(filepath.Dir(dir)) == "Contents" {
		dir = filepath.Join(filepath.Dir(dir), "Resources")
	}
	dictDir := filepath.Join(dir, "jieba_dict")
	if info, err := os.Stat(dictDir); err == nil && info.IsDir() {
		return dictDir
	}
	return ""
}
