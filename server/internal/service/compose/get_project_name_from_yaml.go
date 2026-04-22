package compose

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

func (c *ComposeService) getProjectNameAndServicesFromYaml(yamlPath string) (string, int, error) {
	data, err := os.ReadFile(yamlPath)
	if err != nil {
		return "", 0, err
	}

	var config map[string]interface{}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return "", 0, err
	}

	projectName := filepath.Base(filepath.Dir(yamlPath))
	if name, ok := config["name"].(string); ok && name != "" {
		projectName = name
	}

	serviceCount := 0
	if services, ok := config["services"].(map[string]interface{}); ok {
		serviceCount = len(services)
	}

	return projectName, serviceCount, nil
}