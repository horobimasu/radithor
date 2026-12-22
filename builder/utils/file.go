package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"shared"
	"strings"

	"radithor-builder/store"

	"github.com/go-coff/peln/appender"
	"github.com/horobimasu/gotils"
)

var lastBuildId int64

func GetSameDirFilePath(name string) string {
	path := filepath.Join(store.BuilderDirPath, name)

	_, err := os.Stat(path)
	if err != nil {
		return ""
	}

	return path
}

func FinalizeBuild(
	buildName string,
	filePath string,
	encryptedConfig []byte,
	encryptionKeys []byte,
) error {
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file data - %v", err)
	}

	newFileData, err := appender.Append(fileData, []appender.Section{
		{
			Name:            shared.RADITHOR_CONFIG_PE_SECTION_NAME,
			Data:            encryptedConfig,
			Characteristics: appender.DefaultCharacteristics,
		},
	})

	if err != nil {
		return fmt.Errorf("failed to add config to build - %v", err)
	}

	newBuildPath, err := writeToBuildsDir(buildName, newFileData)
	if err != nil {
		return fmt.Errorf("failed to write build - %v", err)
	}

	err = gotils.ReplaceFileBytesFromLeading(
		newBuildPath,
		shared.RADITHOR_ENCRYPTION_KEYS_FINGERPRINT,
		append(shared.RADITHOR_ENCRYPTION_KEYS_FINGERPRINT, encryptionKeys...),
	)

	if err != nil {
		return fmt.Errorf("failed to patch build encryption keys - %v", err)
	}

	LogInfo("wrote build for %q to: %s", buildName, newBuildPath)

	return nil
}

func writeToBuildsDir(name string, data []byte) (string, error) { // where it wrote to, err
	buildsDir := filepath.Join("..", ".builds")

	err := os.MkdirAll(buildsDir, 0775)
	if err != nil {
		return "", err
	}

	if store.DEBUG {
		writeTo := filepath.Join(buildsDir, name)

		err = os.WriteFile(writeTo, data, 0666)
		if err != nil {
			return "", err
		}

		absolute, err := filepath.Abs(writeTo)
		if err != nil {
			return writeTo, nil
		}

		return absolute, nil
	}

	items, err := os.ReadDir(buildsDir)
	if err != nil {
		return "", err
	}

	if store.BuildId != lastBuildId {
		for _, item := range items {
			if !strings.HasPrefix(item.Name(), "latest-") {
				continue
			}

			newName := strings.TrimPrefix(item.Name(), "latest-")

			oldPath := filepath.Join(buildsDir, item.Name())
			newPath := filepath.Join(buildsDir, newName)

			err := os.Rename(oldPath, newPath)
			if err != nil {
				return "", err
			}

			break // there will always only be 1
		}
	}

	lastBuildId = store.BuildId

	var tag string
	if store.BuildTag != "" {
		tag = fmt.Sprintf("-%s", store.BuildTag)
	}

	newDirPath := filepath.Join(buildsDir, fmt.Sprintf("latest-%d%s", store.BuildId, tag))

	err = os.MkdirAll(newDirPath, 0755)
	if err != nil {
		return "", err
	}

	writeTo := filepath.Join(newDirPath, name)

	err = os.WriteFile(writeTo, data, 0666)
	if err != nil {
		return "", err
	}

	absolute, err := filepath.Abs(writeTo)
	if err != nil {
		return writeTo, nil
	}

	return absolute, nil
}
