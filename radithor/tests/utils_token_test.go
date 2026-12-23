package tests

import (
	"testing"

	"radithor/utils"

	"golang.org/x/sys/windows"
)

func TestGetOwnPrivilege(t *testing.T) {
	proc := windows.CurrentProcess()

	privileges, err := utils.GetPrivilegesByHandle(proc)
	if err != nil {
		t.Fatal(err)
	}

	for _, privilege := range privileges {
		if privilege.Err != nil {
			t.Logf("[%s] %s - %v", privilege.Status, privilege.Name, privilege.Err)
			continue
		}

		t.Logf("[%s] %s", privilege.Status, privilege.Name)
	}
}
