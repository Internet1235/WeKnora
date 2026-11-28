// Command copy-jieba-dict stages the runtime data from the selected gojieba dependency.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] == "" {
		fmt.Fprintln(os.Stderr, "usage: copy-jieba-dict <destination directory>")
		os.Exit(2)
	}
	cmd := exec.Command("go", "list", "-f", "{{.Dir}}", "github.com/yanyiwu/gojieba")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}
	src := filepath.Join(strings.TrimSpace(string(out)), "deps", "cppjieba")
	dst := os.Args[1]
	if err := os.MkdirAll(dst, 0o755); err != nil {
		log.Fatal(err)
	}
	for _, name := range []string{
		"dict/jieba.dict.utf8", "dict/hmm_model.utf8", "dict/user.dict.utf8",
		"dict/idf.utf8", "dict/stop_words.utf8", "LICENSE",
	} {
		path := filepath.Join(src, name)
		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		if len(data) == 0 {
			log.Fatalf("empty Jieba resource: %s", path)
		}
		if err := os.WriteFile(filepath.Join(dst, filepath.Base(name)), data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
