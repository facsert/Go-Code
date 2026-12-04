package req

import (
    "fmt"
    "io"
    "encoding/json"
    "os"
    "net/http"
    "path/filepath"
)

func Get(url string) (*http.Response, error) {
	c, err := NewGet(url)
	if err != nil {
		return nil, err
	}

	r, err := c.Do()
	if err != nil {
		return nil, err
	}
    return r, nil
}

func Post(url string, body []byte) (*http.Response, error) {
	c, err := NewPost(url)
	if err != nil {
		return nil, err
	}
	r, err := c.SetBody(body).Do()
	if err != nil {
		return nil, err
	}
    return r, nil
}

func ReadBodyAs[T any](r *http.Response, data *T) error {
	if r == nil {
		return fmt.Errorf("response is nil")
	}
	if r.Body == nil {
		return fmt.Errorf("response body is nil")
	}
    defer r.Body.Close()

	if data == nil {
		return fmt.Errorf("data is nil")
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("read body failed: %w", err)
	}
	err = json.Unmarshal(body, data)
	if err != nil {
		return fmt.Errorf("parse body %v failed: %w", body, err)
	}
	return nil
}

func LoadFile(r *http.Response, path string) error {
	if r == nil {
		return fmt.Errorf("response is nil")
	}
	if r.Body == nil {
		return fmt.Errorf("response body is nil")
	}
    defer r.Body.Close()

    dir := filepath.Dir(path)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return err
    }
    tmp, err := os.CreateTemp(dir, ".loadingFile-*")
    if err != nil {
        return err
    }
    tmpName := tmp.Name()
    defer os.Remove(tmpName)

    _, err = io.Copy(tmp, r.Body)
	if err != nil {
        tmp.Close()
		return fmt.Errorf("load file %s failed: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close download file failed: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename download file failed: %w", err)
	}

	return nil
}