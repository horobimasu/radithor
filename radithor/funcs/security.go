package funcs

import (
	"github.com/horobimasu/windowsx"
	"golang.org/x/sys/windows"
)

// this denys some other things too
// whatever uses 0x0001
func DenyTerminate(deny bool) error {
	var descriptorStr string

	if deny {
		descriptorStr = "D:(D;;0x0001;;;WD)"
	} else {
		descriptorStr = "D:(A;;0x1FFFFF;;;WD)"
	}

	descriptor, err := windows.SecurityDescriptorFromString(descriptorStr)
	if err != nil {
		return err
	}

	proc := windows.CurrentProcess()

	return windows.SetKernelObjectSecurity(
		proc,
		windows.DACL_SECURITY_INFORMATION,
		descriptor,
	)
}

func SetCritical(critical bool) error {
	err := windowsx.RtlAdjustPrivilege(windowsx.SE_DEBUG_PRIVILEGE, true, false, nil)
	if err != nil {
		return err
	}

	return windowsx.RtlSetProcessIsCritical(critical, nil, false)
}
