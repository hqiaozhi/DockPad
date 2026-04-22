package compose

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

func (c *ComposeService) getProjectNameFromYaml(yamlPath string) (string, error) {
	data, err := os.ReadFile(yamlPath)
	if err != nil {
		return "", err
	}

	var config map[string]interface{}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return "", err
	}

	if name, ok := config["name"].(string); ok && name != "" {
		return name, nil
	}

	return filepath.Base(filepath.Dir(yamlPath)), nil
}