package tests

import (
	"runtime"
	"testing"
	"time"

	"radithor/funcs"
)

const _JUMPSCARE_IMG_PATH = "%USERPROFILE%\\Desktop\\Jumpscare.png"

func TestJumpscare(t *testing.T) {
	jumpscare := make(chan struct{})

	go func() {
		defer close(jumpscare)

		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		err := funcs.ShowJumpscareWindow(_JUMPSCARE_IMG_PATH)
		if err != nil {
			t.Fatalf("failed to jumpscare - %v", err)
		}
	}()

	go func() {
		time.Sleep(300 * time.Millisecond)
		funcs.ClearJumpscareWindow()
	}()

	t.Log("jumpscared!")
	<-jumpscare
}
