//go:build cgo

package types

import (
	"slices"
	"testing"
)

func TestJiebaSegmentation(t *testing.T) {
	want := []string{"南京市", "长江大桥"}
	if got := Jieba.Cut("南京市长江大桥", false); !slices.Equal(got, want) {
		t.Fatalf("Jieba.Cut() = %q, want %q", got, want)
	}
}
