package utils

import (
	"unsafe"

	"github.com/horobimasu/windowsx"
	"golang.org/x/sys/windows"
)

const (
	PRIVILEGE_STATUS_DISABLED = "DISABLED"
	PRIVILEGE_STATUS_ENABLED  = "ENABLED"
	PRIVILEGE_STATUS_REMOVED  = "REMOVED"
	PRIVILEGE_STATUS_UNKNOWN  = "UNKNOWN"
)

type PrivilegeInfo struct {
	Name   string
	Status string
	Err    error
}

func GetPrivilegesByHandle(handle windows.Handle) ([]PrivilegeInfo, error) {
	var token windows.Token

	err := windows.OpenProcessToken(handle, windows.TOKEN_QUERY, &token)
	if err != nil {
		return nil, err
	}

	defer token.Close()

	var size uint32
	windows.GetTokenInformation(token, windows.TokenPrivileges, nil, 0, &size)

	buffer := make([]byte, size)

	err = windows.GetTokenInformation(token, windows.TokenPrivileges, &buffer[0], size, &size)
	if err != nil {
		return nil, err
	}

	privileges := unsafe.Slice(
		(*windows.LUIDAndAttributes)(unsafe.Pointer(&buffer[4])),
		*(*uint32)(unsafe.Pointer(&buffer[0])),
	)

	var privilegeInfo []PrivilegeInfo

	for _, privilege := range privileges {
		status := PRIVILEGE_STATUS_DISABLED

		name, err := windowsx.LookupPrivilegeName(
			windows.StringToUTF16Ptr(""),
			&windowsx.Luid{
				HighPart: privilege.Luid.HighPart,
				LowPart:  privilege.Luid.LowPart,
			},
		)

		if err != nil {
			status = PRIVILEGE_STATUS_UNKNOWN

			privilegeInfo = append(privilegeInfo, PrivilegeInfo{
				Name:   name,
				Status: status,
				Err:    err,
			})

			continue
		}

		if privilege.Attributes&windows.SE_PRIVILEGE_ENABLED != 0 {
			status = PRIVILEGE_STATUS_ENABLED
		}

		if privilege.Attributes&windows.SE_PRIVILEGE_REMOVED != 0 {
			status = PRIVILEGE_STATUS_REMOVED
		}

		privilegeInfo = append(privilegeInfo, PrivilegeInfo{
			Name:   name,
			Status: status,
		})
	}

	return privilegeInfo, nil
}
