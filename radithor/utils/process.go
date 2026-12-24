package utils

import (
	"errors"
	"math/rand"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/horobimasu/windowsx"
	"golang.org/x/sys/windows"
)

type ProcInfo struct {
	Name string
	Pid  uint32
}

type WindowProcInfo struct {
	Info   ProcInfo
	Title  string
	Handle uintptr
}

func GetProcFullPathFromPid(pid uint32) (string, error) {
	handle, err := windows.OpenProcess(
		windows.PROCESS_QUERY_LIMITED_INFORMATION,
		false,
		pid,
	)

	if err != nil {
		return "", err
	}

	defer windows.CloseHandle(handle)

	buffer := make([]uint16, windows.MAX_PATH)
	bufferLen := uint32(len(buffer))

	err = windows.QueryFullProcessImageName(handle, 0, &buffer[0], &bufferLen)
	if err != nil {
		return "", err
	}

	return windows.UTF16ToString(buffer[:bufferLen]), nil
}

func GetWindowTitlesFromPid(pid uint32, lowerCase bool) ([]string, error) {
	var result []string

	err := windows.EnumWindows(syscall.NewCallback(func(handle windows.HWND, _ uintptr) uintptr {
		var itsPid uint32
		windows.GetWindowThreadProcessId(handle, &itsPid)

		if itsPid != pid {
			return 1
		}

		title, err := windowsx.GetWindowText(uintptr(handle))
		if err == nil && title != "" {
			if lowerCase {
				title = strings.ToLower(title)
			}

			result = append(result, title)
		}

		return 1
	}), nil)

	if err != nil {
		return nil, err
	}

	return result, nil
}

func GetProcNameFromPid(pid uint32) (string, error) {
	proc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", err
	}

	defer windows.CloseHandle(proc)

	buffer := make([]uint16, 1204)
	bufferLen := uint32(len(buffer))

	err = windows.QueryFullProcessImageName(proc, 0, &buffer[0], &bufferLen)
	if err != nil {
		return "", err
	}

	path := windows.UTF16ToString(buffer)

	return filepath.Base(path), nil
}

func GetAllVisibleProcs() ([]WindowProcInfo, error) {
	var procs []WindowProcInfo

	err := windows.EnumWindows(syscall.NewCallback(func(handle windows.HWND, _ uintptr) uintptr {
		visible := windows.IsWindowVisible(handle)
		if !visible {
			return 1
		}

		var pid uint32
		windows.GetWindowThreadProcessId(windows.HWND(handle), &pid)

		name, err := GetProcFullPathFromPid(pid)
		if err != nil {
			return 1
		}

		title, err := windowsx.GetWindowText(uintptr(handle))
		if err != nil {
			return 1
		}

		procs = append(procs, WindowProcInfo{
			Info: ProcInfo{
				Pid:  pid,
				Name: name,
			},
			Title:  title,
			Handle: uintptr(handle),
		})

		return 1
	}), nil)

	if err != nil {
		return nil, err
	}

	return procs, nil
}

func GetAllRunningProcs() ([]ProcInfo, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}

	defer windows.CloseHandle(snap)

	var proc windows.ProcessEntry32
	proc.Size = uint32(unsafe.Sizeof(proc))

	err = windows.Process32First(snap, &proc)
	if err != nil {
		return nil, err
	}

	var procs []ProcInfo

	for {
		procs = append(procs, ProcInfo{
			Name: windows.UTF16ToString(proc.ExeFile[:]),
			Pid:  proc.ProcessID,
		})

		err := windows.Process32Next(snap, &proc)
		if err != nil {
			if err == syscall.ERROR_NO_MORE_FILES {
				break
			}

			return nil, err
		}
	}

	if len(procs) == 0 {
		return nil, errors.New("failed to get any processes")
	}

	return procs, nil
}

func GetRandomRunningProc() (ProcInfo, error) {
	procs, err := GetAllRunningProcs()
	if err != nil {
		return ProcInfo{}, err
	}

	return procs[rand.Intn(len(procs))], nil
}
