package tests

import (
	"testing"

	"radithor/utils"
)

const (
	_ROOT_DIR  = "C:\\"
	_MAX_DEPTH = 2
)

func TestGenFileTree(t *testing.T) {
	tree, err := utils.GenFileTree(_ROOT_DIR, _MAX_DEPTH)
	if err != nil {
		t.Fatalf("failed to gen tree - %v", err)
	}

	t.Logf("\n%s", tree)
}
