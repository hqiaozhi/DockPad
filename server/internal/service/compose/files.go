package compose

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

func (c *ComposeService) ListFiles(ctx context.Context, dirPath string) ([]FileInfo, error) {
	if dirPath == "" {
		dirPath = c.DefaultDir
	} else if !filepath.IsAbs(dirPath) {
		dirPath = filepath.Join(c.DefaultDir, dirPath)
	}

	if !c.isPathSafe(dirPath) {
		return nil, ErrPathNotAllowed
	}

	absDir, err := filepath.Abs(dirPath)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(absDir, c.DefaultDir) {
		return nil, ErrPathNotAllowed
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	var files []FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		fullPath := filepath.Join(dirPath, entry.Name())
		relPath, _ := filepath.Rel(c.DefaultDir, fullPath)
		files = append(files, FileInfo{
			Name:    entry.Name(),
			Path:    relPath,
			IsDir:   entry.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime().Unix(),
		})
	}

	return files, nil
}

func (c *ComposeService) ReadFile(ctx context.Context, filePath string) (string, error) {
	if !filepath.IsAbs(filePath) {
		filePath = filepath.Join(c.DefaultDir, filePath)
	}

	if !c.isPathSafe(filePath) {
		return "", ErrPathNotAllowed
	}

	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(absPath, c.DefaultDir) {
		return "", ErrPathNotAllowed
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func (c *ComposeService) CreateFile(ctx context.Context, req CreateFileReq) error {
	dirPath := req.DirPath
	if dirPath == "" {
		dirPath = c.DefaultDir
	} else if !filepath.IsAbs(dirPath) {
		dirPath = filepath.Join(c.DefaultDir, dirPath)
	}

	if !c.isPathSafe(dirPath) {
		return ErrPathNotAllowed
	}

	absDir, err := filepath.Abs(dirPath)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(absDir, c.DefaultDir) {
		return ErrPathNotAllowed
	}

	if req.IsDir {
		return os.MkdirAll(filepath.Join(dirPath, req.FileName), 0755)
	}

	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return err
	}

	filePath := filepath.Join(dirPath, req.FileName)
	return os.WriteFile(filePath, []byte(req.Content), 0644)
}

func (c *ComposeService) UpdateFile(ctx context.Context, req UpdateFileReq) error {
	filePath := req.FilePath
	if !filepath.IsAbs(filePath) {
		filePath = filepath.Join(c.DefaultDir, filePath)
	}

	if !c.isPathSafe(filePath) {
		return ErrPathNotAllowed
	}

	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(absPath, c.DefaultDir) {
		return ErrPathNotAllowed
	}

	return os.WriteFile(filePath, []byte(req.Content), 0644)
}

func (c *ComposeService) DeleteFile(ctx context.Context, req DeleteFileReq) error {
	filePath := req.FilePath
	if !filepath.IsAbs(filePath) {
		filePath = filepath.Join(c.DefaultDir, filePath)
	}

	if !c.isPathSafe(filePath) {
		return ErrPathNotAllowed
	}

	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(absPath, c.DefaultDir) {
		return ErrPathNotAllowed
	}

	info, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return os.RemoveAll(filePath)
	}
	return os.Remove(filePath)
}

func (c *ComposeService) isPathSafe(path string) bool {
	if path == "" {
		return false
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	if !strings.HasPrefix(absPath, c.DefaultDir) {
		return false
	}
	return !strings.Contains(path, "..")
}