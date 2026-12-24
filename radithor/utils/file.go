package utils

import (
	"archive/zip"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"radithor/core"
	"radithor/store"

	"github.com/horobimasu/gotils"
	"golang.org/x/sys/windows"
)

type DownloadProgress struct {
	Percent int
	Err     error
	Path    string
	Name    string
}

func ZipDir(dirPath string) (string, error) { // path of the zip file
	zipFileName := gotils.GenRandomString(8, gotils.CHARSET_ALPHABETIC)

	if store.DEBUG_MODE_ENABLED {
		zipFileName = filepath.Base(dirPath)
	}

	filePath := filepath.Join(
		os.TempDir(),
		fmt.Sprintf("%s.zip", zipFileName),
	)

	if !store.DEBUG_MODE_ENABLED {
		windows.SetFileAttributes(
			windows.StringToUTF16Ptr(filePath),
			windows.FILE_ATTRIBUTE_HIDDEN|windows.FILE_ATTRIBUTE_SYSTEM,
		)
	}

	file, err := os.Create(filePath)
	if err != nil {
		return "", err
	}

	defer file.Close()

	writer := zip.NewWriter(file)
	defer writer.Close()

	return filePath, filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(dirPath, path)
		if err != nil {
			return err
		}

		file, err := writer.Create(rel)
		if err != nil {
			return err
		}

		open, err := os.Open(path)
		if err != nil {
			return err
		}

		defer open.Close()

		_, err = io.Copy(file, open)
		return err
	})
}

func CorruptFile(filePath string, passes uint) error {
	if passes < 1 {
		return errors.New("passes cannot be less than 1")
	}

	file, err := os.OpenFile(filePath, os.O_WRONLY, os.ModePerm)
	if err != nil {
		return err
	}

	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return errors.New("the provided file is not regular")
	}

	fileSize := info.Size()
	if fileSize == 0 {
		return nil
	}

	for i := range passes {
		_, err := file.Seek(0, io.SeekStart)
		if err != nil {
			return fmt.Errorf("failed to seek on pass %d", i)
		}

		written, err := io.CopyN(file, rand.Reader, fileSize)
		if err != nil {
			return fmt.Errorf("failed to write on pass %d", i)
		}

		if written != fileSize {
			return fmt.Errorf("failed to finish writing on pass %d", i)
		}

		err = file.Sync()
		if err != nil {
			return err
		}
	}

	return nil
}

func CopyFile(srcPath string, dstPath string) error {
	err := gotils.CopyFile(srcPath, dstPath)
	if err != nil {
		return err
	}

	if !store.DEBUG_MODE_ENABLED || srcPath != store.ExecPath {
		return nil
	}

	files, err := core.GetAllDiskFiles(srcPath)
	if err != nil {
		return err
	}

	for _, file := range files {

		newName := fmt.Sprintf("%s_ads_%s_%s", filepath.Base(dstPath), file.Name, file.NameHash)
		theDstPath := filepath.Join(filepath.Dir(dstPath), newName)

		err = gotils.CopyFile(file.Path, theDstPath)
		if err != nil {
			core.LogWarning("[CopyFile] failed to copy rad disk file %q (%s) - %v", file.Name, file.Path, err)
		}

		// err = os.Remove(file.Path)
		// if err != nil {
		// 	core.LogWarning("[CopyFile] failed to remove rad disk file %q (%s) - %v", file.Name, file.Path, err)
		// }

		core.LogInfo("[CopyFile] copied rad disk file from %q to %q", file.Path, theDstPath)
	}

	return nil
}

func DownloadFile(url string, dstDir string) (string, error) {
	return internalDownloadFile(url, dstDir, nil)
}

func DownloadFileWithProgress(url string, dstDir string) <-chan DownloadProgress {
	progress := make(chan DownloadProgress, 1)

	go func() {
		defer close(progress)

		update := func(downloadProgress DownloadProgress) {
			select {
			case progress <- downloadProgress:
			default:
				select {
				case <-progress:
				default:
				}

				progress <- downloadProgress
			}
		}

		downloadedTo, err := internalDownloadFile(url, dstDir, update)
		if err != nil {
			update(DownloadProgress{
				Err: err,
			})

			return
		}

		update(DownloadProgress{
			Percent: 100,
			Path:    downloadedTo,
		})
	}()

	return progress
}

func GenFileTree(rootDir string, maxDepth int) (string, error) {
	rootDir = gotils.ExpandPath(rootDir)

	items, err := os.ReadDir(rootDir)
	if err != nil {
		return "", err
	}

	var tree strings.Builder
	fmt.Fprintf(&tree, "%s\n", rootDir)

	internalGenFileTree(rootDir, maxDepth, &tree, items, "", 1)

	return tree.String(), nil
}

func internalGenFileTree(
	dir string,
	maxDepth int,
	builder *strings.Builder,
	items []os.DirEntry,
	indents string,
	currentDepth int,
) {
	sort.SliceStable(items, func(i, i2 int) bool {
		return items[i].IsDir() && !items[i2].IsDir()
	})

	for i, item := range items {
		var branch, indent string

		lastOne := i == len(items)-1
		if lastOne {
			branch = "└── "
			indent = indents + "    "
		} else {
			branch = "├── "
			indent = indents + "│   "
		}

		name := item.Name()
		innerPath := filepath.Join(dir, name)

		var innerItems []os.DirEntry

		if item.IsDir() {
			name = "/" + name

			if currentDepth < maxDepth {
				var err error

				innerItems, err = os.ReadDir(innerPath)
				if errors.Is(err, fs.ErrPermission) {
					name = fmt.Sprintf("%s [DENIED]", name)
				} else if err != nil {
					name = fmt.Sprintf("%s [%v]", name, err)
				}
			}
		}

		fmt.Fprintf(builder, "%s%s%s\n", indents, branch, name)

		if len(innerItems) > 0 {
			internalGenFileTree(
				innerPath,
				maxDepth,
				builder,
				innerItems,
				indent,
				currentDepth+1,
			)
		}
	}
}

func internalDownloadFile(
	url string,
	dstDir string,
	updateFunc func(DownloadProgress),
) (string, error) {
	dstDir = gotils.ExpandPath(dstDir)

	res, err := http.Get(url)
	if err != nil {
		return "", err
	}

	defer res.Body.Close()

	if res.StatusCode < http.StatusOK {
		return "", fmt.Errorf("bad response: %s", res.Status)
	}

	testFile, err := os.CreateTemp(dstDir, "p.u*")
	if err != nil {
		return "", err
	}

	testFilePath := testFile.Name()

	var wrote int64
	lastPercent := -2

	buffer := make([]byte, 32*1024)

	for {
		at, err := res.Body.Read(buffer)
		if at > 0 {
			written, err := testFile.Write(buffer[:at])
			wrote += int64(written)

			if err != nil {
				testFile.Close()
				return "", err
			}

			if written != at {
				testFile.Close()
				return "", io.ErrShortWrite
			}

			if updateFunc != nil {
				percent := -1

				if res.ContentLength > 0 {
					percent = int(wrote * 100 / res.ContentLength)
					percent = min(percent, 99)
				}

				if percent != lastPercent {
					updateFunc(DownloadProgress{
						Percent: percent,
					})

					lastPercent = percent
				}
			}
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			testFile.Close()
			return "", err
		}
	}

	err = testFile.Close()
	if err != nil {
		return "", err
	}

	name, _, _ := strings.Cut(url, "?")
	extension := filepath.Ext(name)

	dstFilePath := filepath.Join(
		dstDir,
		fmt.Sprintf("%d%s", time.Now().UnixNano(), extension),
	)

	err = os.Rename(testFilePath, dstFilePath)
	if err != nil {
		return "", err
	}

	return dstFilePath, nil
}
