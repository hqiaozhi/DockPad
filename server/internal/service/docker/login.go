package docker

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/moby/moby/client"
)

// getDockerConfigPath 获取Docker配置文件路径
func getDockerConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, ".docker", "config.json"), nil
}

// readDockerConfig 读取Docker配置文件
func readDockerConfig(configPath string) (map[string]interface{}, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// 配置文件不存在，返回空配置
			return map[string]interface{}{
				"auths": map[string]interface{}{},
			}, nil
		}
		return nil, err
	}

	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// 确保 auths 字段存在
	if _, ok := config["auths"]; !ok {
		config["auths"] = map[string]interface{}{}
	}

	return config, nil
}

// writeDockerConfig 写入Docker配置文件
func writeDockerConfig(configPath string, config map[string]interface{}) error {
	// 确保目录存在
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	newData, err := json.MarshalIndent(config, "", "\t")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, newData, 0600)
}

// Login 登录到Docker仓库（使用用户名密码）
func (s *DockerService) Login(ctx context.Context, username, password, serverAddress string) error {
	_, err := s.Client.RegistryLogin(ctx, client.RegistryLoginOptions{
		Username:      username,
		Password:      password,
		ServerAddress: serverAddress,
	})
	return err
}

// Logout 从Docker仓库登出（使用用户名密码方式）
func (s *DockerService) Logout(ctx context.Context, serverAddress string) error {
	configPath, err := getDockerConfigPath()
	if err != nil {
		return err
	}

	config, err := readDockerConfig(configPath)
	if err != nil {
		return err
	}

	normalizedAddr := normalizeRegistryAddress(serverAddress)

	if auths, ok := config["auths"].(map[string]interface{}); ok {
		if _, exists := auths[normalizedAddr]; exists {
			delete(auths, normalizedAddr)
		} else {
			for key := range auths {
				if normalizeRegistryAddress(key) == normalizedAddr {
					delete(auths, key)
					break
				}
			}
		}
		if len(auths) == 0 {
			delete(config, "auths")
		}
	}

	return writeDockerConfig(configPath, config)
}

func normalizeRegistryAddress(addr string) string {
	addr = strings.TrimSuffix(addr, "/")
	addr = strings.TrimPrefix(addr, "https://")
	addr = strings.TrimPrefix(addr, "http://")
	if addr == "docker.io" {
		return "https://index.docker.io/v1/"
	}
	if !strings.Contains(addr, "/") {
		addr = addr + "/library"
	}
	return addr
}

// LoginWithAuth 使用auth字段登录到Docker仓库（直接操作config.json文件）
func (s *DockerService) LoginWithAuth(serverAddress, auth string) error {
	configPath, err := getDockerConfigPath()
	if err != nil {
		return err
	}

	config, err := readDockerConfig(configPath)
	if err != nil {
		return err
	}

	// 获取或创建auths
	auths, ok := config["auths"].(map[string]interface{})
	if !ok {
		auths = map[string]interface{}{}
		config["auths"] = auths
	}

	// 添加或更新指定仓库的认证信息
	auths[serverAddress] = map[string]interface{}{
		"auth": auth,
	}

	return writeDockerConfig(configPath, config)
}

// GetLoggedInRegistries 获取已登录的仓库地址
func (s *DockerService) GetLoggedInRegistries() ([]string, error) {
	configPath, err := getDockerConfigPath()
	if err != nil {
		return nil, err
	}

	config, err := readDockerConfig(configPath)
	if err != nil {
		return nil, err
	}

	var registries []string
	if auths, ok := config["auths"].(map[string]interface{}); ok {
		for registry := range auths {
			registries = append(registries, registry)
		}
	}

	return registries, nil
}
