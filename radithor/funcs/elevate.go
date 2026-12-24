package funcs

import (
	"os"

	"radithor/core"
	"radithor/store"

	"shared/config"

	"golang.org/x/sys/windows"
)

func ElevateWithConfig() {
	verb := windows.StringToUTF16Ptr("runas")
	file := windows.StringToUTF16Ptr(store.ExecPath)
	dir := windows.StringToUTF16Ptr(store.ExecDir)

	if config.GetConfigAny[bool](store.FORCE_ADMIN) {
		for {
			err := windows.ShellExecute(0, verb, file, nil, dir, windows.SW_HIDE)
			if err != nil {
				continue
			}

			core.LogInfo("[ElevateWithConfig] uac accepted, relaunching...")

			core.RemoveMutex()
			os.Exit(0)
		}
	}

	if config.GetConfigAny[bool](store.PROMPT_ADMIN) {
		err := windows.ShellExecute(0, verb, file, nil, dir, windows.SW_SHOW)
		if err == nil {
			core.LogInfo("[ElevateWithConfig] uac accepted, relaunching...")

			core.RemoveMutex()
			os.Exit(0)
		}

		if !config.GetConfigAny[bool](store.CONTINUE_WITHOUT_ADMIN) {
			core.LogError("[ElevateWithConfig] uac failed, cant continue without")

			core.RemoveMutex()
			os.Exit(0)
		}

		core.LogInfo("[ElevateWithConfig] uac failed, continuing without")
	}
}

func ElevateBypassUac() {

}
