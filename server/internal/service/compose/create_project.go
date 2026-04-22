package compose

import (
	"context"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

func (c *ComposeService) CreateProject(ctx context.Context, req CreateProjectReq) (*CreateProjectRes, error) {
	dirPath := req.DirPath
	if dirPath == "" || dirPath == "." {
		dirPath = c.DefaultDir
	} else if !filepath.IsAbs(dirPath) {
		dirPath = filepath.Join(c.DefaultDir, dirPath)
	}

	yamlPath := filepath.Join(dirPath, "docker-compose.yml")

	content := req.Content

	err := os.MkdirAll(dirPath, 0755)
	if err != nil {
		return nil, err
	}

	tmpFile := yamlPath + ".tmp"
	err = os.WriteFile(tmpFile, []byte(content), 0644)
	if err != nil {
		return nil, err
	}

	projectName, _, _ := c.getProjectNameAndServicesFromYaml(tmpFile)
	if projectName == "" {
		shortUUID := uuid.New().String()[:8]
		projectName = filepath.Base(dirPath) + "-" + shortUUID
		content = "name: " + projectName + "\n" + content
	}

	err = os.WriteFile(yamlPath, []byte(content), 0644)
	_ = os.Remove(tmpFile)
	if err != nil {
		return nil, err
	}

	relYamlPath, _ := filepath.Rel(c.DefaultDir, yamlPath)
	res := &CreateProjectRes{
		Name:     projectName,
		YamlPath: relYamlPath,
		Started:  false,
	}

	if req.Start {
		err = c.UpProject(ctx, yamlPath)
		if err != nil {
			return nil, err
		}
		res.Started = true
	}

	return res, nil
}
