package tests

import (
	"os"
	"testing"

	"radithor/funcs"

	"github.com/horobimasu/gotils"
	"github.com/horobimasu/windowsx"
)

const _SCREENSHOT_FILE_PATH = "%USERPROFILE%\\Desktop\\Screenshot.png"

func TestTakeScreenshot(t *testing.T) {
	windowsx.SetProcessDPIAware() // gets set in store.IniteState() normally

	buffer, err := funcs.CaptureScreen(0, true)
	if err != nil {
		t.Fatalf("failed to take screenshot - %v", err)
	}

	ssPath := gotils.ExpandPath(_SCREENSHOT_FILE_PATH)

	err = os.WriteFile(ssPath, buffer.Bytes(), 0666)
	if err != nil {
		t.Fatalf("failed to write file - %v", err)
	}

	t.Logf("screenshot written to: %s", ssPath)
}
