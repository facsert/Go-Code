package comm

import (
	"fmt"
	"log"
	"strings"
	"os"
	"path/filepath"
	"runtime"
)

var ROOT_PATH string

func Init() {
	defer func() {
		if ROOT_PATH == "" {
			log.Fatalln("get root path failed")
		}
	}()

	// build 可执行文件
	execPath, err := os.Executable()
	if err == nil {
		if !strings.Contains(execPath, "go-build"){
			ROOT_PATH = filepath.Dir(execPath)
			return
		}
	}

	// go run 源码路径
	_, runtimePath, _, ok := runtime.Caller(0)
	if ok && strings.HasSuffix(runtimePath, ".go") {
		ROOT_PATH = filepath.Dir(filepath.Dir(runtimePath))
		return
	}
}

// 获取项目绝对路径
func AbsPath(elems ...string) string {
	for i := (len(elems) - 1); i > 0; i-- {
		if filepath.IsAbs(elems[i]) {
			elems = elems[i:]
			break
		}
	}

	path := filepath.Join(elems...)
	if filepath.IsAbs(path) {
		return  path
	}
	return filepath.Join(ROOT_PATH, path)
}

// 创建路径
func MakeDir(path string) error {
	fileInfo, err := os.Stat(path)
    if os.IsNotExist(err) {
		return os.MkdirAll(path, 0755)
	}
	if err != nil {
		return err
	}
	if fileInfo.IsDir() {
		return fmt.Errorf("%s exists, but not dir", path)
	}
	return nil
}

// 判断文件或路径是否存在
func Exists(dir string) (bool, error) {
    _, err := os.Stat(dir)
	if err == nil { return true, nil }

	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// 获取指定路径下所有文件
func ListDir(root string, abs bool) ([]string, error) {
	files := make([]string, 0, 10)
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil { return err }
		if !info.IsDir() {
			if abs {
				files = append(files, path)
			} else {
				files = append(files, filepath.Base(path))
			}
		}
		return nil
	})
	if err != nil {
		return []string{}, fmt.Errorf("walk error: %w", err)
	}
	return files, nil
}