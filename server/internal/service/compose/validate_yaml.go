package compose

import (
	"context"
	"os"
	"path/filepath"

	"github.com/docker/compose/v5/pkg/api"
)

func (c *ComposeService) ValidateYaml(ctx context.Context, yamlPath string) (*ValidateYamlRes, error) {
	fullPath := yamlPath
	if !filepath.IsAbs(fullPath) {
		fullPath = filepath.Join(c.DefaultDir, yamlPath)
	}

	_, err := os.ReadFile(fullPath)
	if err != nil {
		return &ValidateYamlRes{
			Valid:  false,
			Errors: []string{err.Error()},
		}, err
	}

	_, err = c.ComposeClient.LoadProject(ctx, api.ProjectLoadOptions{
		ConfigPaths: []string{fullPath},
	})
	if err != nil {
		return &ValidateYamlRes{
			Valid:  false,
			Errors: []string{err.Error()},
		}, nil
	}

	return &ValidateYamlRes{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}, nil
}

func (c *ComposeService) ValidateYamlContent(ctx context.Context, yamlContent string) (*ValidateYamlRes, error) {
	tmpDir, err := os.MkdirTemp("", "compose-validate-*")
	if err != nil {
		return &ValidateYamlRes{
			Valid:  false,
			Errors: []string{err.Error()},
		}, err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	tmpFile := filepath.Join(tmpDir, "docker-compose.yml")
	if err := os.WriteFile(tmpFile, []byte(yamlContent), 0644); err != nil {
		return &ValidateYamlRes{
			Valid:  false,
			Errors: []string{err.Error()},
		}, err
	}

	return c.ValidateYaml(ctx, tmpFile)
}
