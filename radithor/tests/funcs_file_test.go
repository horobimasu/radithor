package tests

import (
	"testing"

	"radithor/funcs"
)

const (
	_FILE_PATH = "%USERPROFILE%\\Desktop\\Test.exe"

	_FILE_TO_GET_RESOURCE_FROM = "C:\\Windows\\System32\\calc.exe"
)

func TestSetExeFileFileDescription(t *testing.T) {
	err := funcs.SetExeFileFileDescriptionFromExeFile(_FILE_PATH, _FILE_TO_GET_RESOURCE_FROM)
	if err != nil {
		t.Fatalf("failed to set file description - %v", err)
	}
}

func TestSetExeFileFileIcon(t *testing.T) {
	err := funcs.SetExeFileFileIconFromExeFile(_FILE_PATH, _FILE_TO_GET_RESOURCE_FROM)
	if err != nil {
		t.Fatalf("failed to set file icon - %v", err)
	}
}

func TestGetExeFileFileDescription(t *testing.T) {
	description, err := funcs.GetExeFileDescription(_FILE_TO_GET_RESOURCE_FROM)
	if err != nil {
		t.Fatalf("failed to get file description - %v", err)
	}

	t.Log(description)
}
