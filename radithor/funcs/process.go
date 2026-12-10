package funcs

import (
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const _EXEC_OPTIONS = "SOFTWARE\\Microsoft\\Windows NT\\CurrentVersion\\Image File Execution Options\\"

func SetProcDebugger(name string, debugger string) error {
	key, _, err := registry.CreateKey(registry.LOCAL_MACHINE, _EXEC_OPTIONS+name, registry.SET_VALUE)
	if err != nil {
		return err
	}

	defer key.Close()

	return key.SetStringValue("Debugger", debugger)
}

func UnsetProcDebugger(name string) error {
	err := registry.DeleteKey(registry.LOCAL_MACHINE, _EXEC_OPTIONS+name)
	if err == nil {
		return nil
	}

	key, err := registry.OpenKey(registry.LOCAL_MACHINE, _EXEC_OPTIONS+name, registry.SET_VALUE)
	if err != nil {
		return err
	}

	defer key.Close()

	return key.DeleteValue("Debugger")
}

func TerminateProc(pid uint32) error {
	handle, err := windows.OpenProcess(
		windows.PROCESS_TERMINATE|windows.SYNCHRONIZE,
		false,
		pid,
	)

	if err != nil {
		return err
	}

	defer windows.CloseHandle(handle)

	return windows.TerminateProcess(handle, 0)
}
