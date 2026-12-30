package core

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"radithor/store"

	"github.com/horobimasu/gotils"
	"github.com/horobimasu/windowsx"
	"golang.org/x/sys/windows"
)

var ErrEncryptionKeyNotSet = errors.New("encryption key not yet set")

type DiskFile struct {
	path string
	data []byte
}

type DiskFileInfo struct {
	Path     string
	Name     string
	NameHash string
}

func GetAllDiskFiles(hostFilePath string) ([]DiskFileInfo, error) {
	var info []DiskFileInfo

	if hostFilePath == "" {
		hostFilePath = store.ExecPath
	}

	hostName := filepath.Base(hostFilePath)
	dirPath := filepath.Dir(hostFilePath)

	isAds := strings.Contains(hostFilePath[2:], ":")

	if store.DEBUG_MODE_ENABLED && !isAds {
		items, err := os.ReadDir(dirPath)
		if err != nil {
			return nil, err
		}

		pattern := regexp.MustCompile("^" + regexp.QuoteMeta(hostName) + "_ads_[^_]+_[0-9a-f]{12}$")

		for _, item := range items {
			if item.IsDir() {
				continue
			}

			if !pattern.MatchString(item.Name()) {
				continue
			}

			_, after, _ := strings.Cut(item.Name(), "_ads_")
			split := strings.Split(after, "_")

			info = append(info, DiskFileInfo{
				Path:     filepath.Join(dirPath, item.Name()),
				Name:     split[0],
				NameHash: split[1],
			})
		}
	} else {
		var data windowsx.FindStreamData

		toSearch := hostFilePath
		if isAds {
			_, adsName, _ := strings.Cut(hostFilePath[2:], ":")
			toSearch = strings.TrimSuffix(hostFilePath, ":"+adsName)
		}

		handle, err := windowsx.FindFirstStream(
			windows.StringToUTF16Ptr(toSearch),
			windowsx.FIND_STREAM_INFO_STANDARD,
			&data,
			0,
		)

		if err != nil {
			return nil, err
		}

		defer windows.FindClose(windows.Handle(handle))

		for {
			streamName := windows.UTF16ToString(data.StreamName[:])

			if isAds {
				if store.DEBUG_MODE_ENABLED {
					pattern := regexp.MustCompile("^:.+_ads_[^_]+_[0-9a-f]{12}:\\$DATA$")
					if !pattern.MatchString(streamName) {
						goto findNextStream
					}

					_, after, _ := strings.Cut(streamName, "_ads_")
					split := strings.Split(after, "_")

					info = append(info, DiskFileInfo{
						Path:     fmt.Sprintf("%s%s", toSearch, streamName),
						Name:     split[0],
						NameHash: split[1],
					})

					goto findNextStream
				} else {
					pattern := regexp.MustCompile("^:.+\\.[^_]+_[0-9a-f]{12}:\\$DATA$")
					if !pattern.MatchString(streamName) {
						goto findNextStream
					}
				}
			}

			info = append(info, DiskFileInfo{
				Path: fmt.Sprintf("%s%s", toSearch, streamName),
				Name: streamName,
			})

		findNextStream:
			err = windowsx.FindNextStream(handle, &data)
			if err != nil {
				if errors.Is(err, syscall.Errno(syscall.ERROR_HANDLE_EOF)) {
					break
				}

				return nil, err
			}
		}
	}

	return info, nil
}

func GetOrCreateDiskFile(name string) (*DiskFile, error) {
	// only the logger should get this error
	if !store.IsDiskFileDataEncryptionKeySet {
		return nil, ErrEncryptionKeyNotSet
	}

	fullHash := sha256.Sum256([]byte(name))
	nameHash := hex.EncodeToString(fullHash[:])[:12]

	var adsPath string

	if store.DEBUG_MODE_ENABLED {
		hostName := filepath.Base(store.ExecPath)
		adsName := fmt.Sprintf("%s_ads_%s_%s", hostName, name, nameHash)

		adsPath = filepath.Join(store.ExecDir, adsName)
	} else {
		if store.IsAds {
			adsPath = store.ExecPath + "." + nameHash
		} else {
			adsPath = store.ExecPath + ":" + nameHash
		}
	}

	data, err := os.ReadFile(adsPath)
	if err == nil {
		return &DiskFile{
			path: adsPath,
			data: data,
		}, nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	err = os.MkdirAll(filepath.Dir(adsPath), 0755)
	if err != nil {
		return nil, err
	}

	err = os.WriteFile(adsPath, nil, 0666)
	if err != nil {
		return nil, err
	}

	return &DiskFile{
		path: adsPath,
		data: nil,
	}, nil
}

func (file *DiskFile) WithData(callback func(data []byte) error) error {
	if len(file.data) == 0 {
		return callback(nil)
	}

	if store.DEBUG_MODE_ENABLED {
		return callback(file.data)
	}

	decrypted, err := gotils.DecryptAesGcm(file.data, store.DiskFileDataEncryptionKey[:])
	if err != nil {
		return err
	}

	defer clear(decrypted)

	return callback(decrypted)
}

func (file *DiskFile) WriteDataAndSave(data []byte) error {
	var dataToWrite []byte

	if store.DEBUG_MODE_ENABLED {
		dataToWrite = data
	} else {
		defer clear(data)

		encrypted, err := gotils.EncryptAesGcm(data, store.DiskFileDataEncryptionKey[:])
		if err != nil {
			return err
		}

		dataToWrite = encrypted
	}

	err := os.WriteFile(file.path, dataToWrite, 0666)
	if err != nil {
		return err
	}

	file.data = dataToWrite
	return nil
}

func (file *DiskFile) AppendDataAndSave(newData []byte) error {
	if len(file.data) == 0 {
		return file.WriteDataAndSave(newData)
	}

	var appended []byte

	err := file.WithData(func(data []byte) error {
		appended = make([]byte, len(data)+len(newData))
		coppied := copy(appended, data)
		copy(appended[coppied:], newData)

		return nil
	})

	if err != nil {
		return err
	}

	return file.WriteDataAndSave(appended)
}
