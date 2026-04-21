package compose

import "errors"

var ErrPathNotAllowed = errors.New("path not allowed: must be within default compose directory")

type ProjectInfo struct {
	Name         string `json:"name"`
	WorkDir      string `json:"work_dir"`
	YamlPath     string `json:"yaml_path"`
	Status       string `json:"status"`
	ServiceCount int    `json:"service_count"`
}

type ServiceStatus struct {
	Name       string `json:"name"`
	Image      string `json:"image"`
	Status     string `json:"status"`
	Containers int    `json:"containers"`
}

type FileInfo struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"is_dir"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"mod_time"`
}

type ValidateYamlRes struct {
	Valid    bool     `json:"valid"`
	Errors   []string `json:"errors,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

type CreateProjectReq struct {
	Name    string `json:"name"`
	DirPath string `json:"dir_path"`
	Content string `json:"content"`
	Start   bool   `json:"start"`
}

type CreateProjectRes struct {
	Name     string `json:"name"`
	YamlPath string `json:"yaml_path"`
	Started  bool   `json:"started"`
}

type ListFilesReq struct {
	DirPath string `json:"dir_path"`
}

type CreateFileReq struct {
	DirPath  string `json:"dir_path"`
	FileName string `json:"file_name"`
	Content  string `json:"content"`
	IsDir    bool   `json:"is_dir"`
}

type UpdateFileReq struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}

type DeleteFileReq struct {
	FilePath string `json:"file_path"`
}
