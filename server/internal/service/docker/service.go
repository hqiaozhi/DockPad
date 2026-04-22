package docker

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

// StartDockerService 启动Docker服务
func (s *DockerService) StartDockerService() error {
	if runtime.GOOS == "linux" {
		cmd := exec.Command("sudo", "systemctl", "start", "docker")
		return cmd.Run()
	}
	cmd := exec.Command("open", "-a", "Docker")
	if err := cmd.Run(); err != nil {
		return err
	}
	for i := 0; i < 30; i++ {
		cmd := exec.Command("docker", "info")
		if cmd.Run() == nil {
			return nil
		}
		time.Sleep(1 * time.Second)
	}
	return fmt.Errorf("docker 启动超时")
}

// StopDockerService 停止Docker服务
func (s *DockerService) StopDockerService() error {
	var cmd *exec.Cmd
	if runtime.GOOS == "linux" {
		cmd = exec.Command("sudo", "systemctl", "stop", "docker")
		return cmd.Run()
	}
	cmd = exec.Command("osascript", "-e", `tell application "Docker" to quit`)
	_ = cmd.Run()
	time.Sleep(2 * time.Second)
	killCmd := exec.Command("pkill", "-9", "-x", "com.docker.hyperkit")
	_ = killCmd.Run()
	return nil
}

// RestartDockerService 重启Docker服务
func (s *DockerService) RestartDockerService() error {
	if runtime.GOOS == "linux" {
		cmd := exec.Command("sudo", "systemctl", "restart", "docker")
		return cmd.Run()
	}
	if err := s.StopDockerService(); err != nil {
		return err
	}
	return s.StartDockerService()
}

// CheckDockerServiceStatus 检查Docker服务状态
func (s *DockerService) CheckDockerServiceStatus() (string, error) {
	cmd := exec.Command("docker", "info")
	_, err := cmd.CombinedOutput()
	if err != nil {
		return "offline", nil
	}
	return "running", nil
}

const daemonConfigPath = "/etc/docker/daemon.json"

// GetRegistryMirrors 获取当前配置的镜像仓库列表
func (s *DockerService) GetRegistryMirrors() ([]RegistryMirror, error) {
	data, err := os.ReadFile(daemonConfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []RegistryMirror{}, nil
		}
		return nil, fmt.Errorf("读取 daemon.json 失败: %w", err)
	}

	var config DaemonConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析 daemon.json 失败: %w", err)
	}

	mirrorMap := make(map[string]bool)
	for _, insecure := range config.InsecureRegistries {
		mirrorMap[insecure] = true
	}

	result := make([]RegistryMirror, 0, len(config.RegistryMirrors))
	for _, url := range config.RegistryMirrors {
		result = append(result, RegistryMirror{
			URL:      url,
			Insecure: mirrorMap[url],
		})
	}

	return result, nil
}

// AddRegistryMirrors 批量添加镜像仓库
func (s *DockerService) AddRegistryMirrors(req AddRegistryMirrorReq) error {
	config, err := s.loadDaemonConfig()
	if err != nil {
		return err
	}

	for _, mirror := range req.Mirrors {
		exists := false
		for _, existing := range config.RegistryMirrors {
			if existing == mirror {
				exists = true
				break
			}
		}
		if !exists {
			config.RegistryMirrors = append(config.RegistryMirrors, mirror)
		}
	}

	if req.Insecure {
		for _, mirror := range req.Mirrors {
			exists := false
			for _, existing := range config.InsecureRegistries {
				if existing == mirror {
					exists = true
					break
				}
			}
			if !exists {
				config.InsecureRegistries = append(config.InsecureRegistries, mirror)
			}
		}
	}

	return s.saveDaemonConfig(config)
}

// RemoveRegistryMirror 删除镜像仓库
func (s *DockerService) RemoveRegistryMirror(mirror string) error {
	config, err := s.loadDaemonConfig()
	if err != nil {
		return err
	}

	found := false
	newMirrors := make([]string, 0, len(config.RegistryMirrors))
	for _, existing := range config.RegistryMirrors {
		if existing == mirror {
			found = true
			continue
		}
		newMirrors = append(newMirrors, existing)
	}
	config.RegistryMirrors = newMirrors

	newInsecure := make([]string, 0, len(config.InsecureRegistries))
	for _, existing := range config.InsecureRegistries {
		if existing == mirror {
			continue
		}
		newInsecure = append(newInsecure, existing)
	}
	config.InsecureRegistries = newInsecure

	if !found {
		return fmt.Errorf("镜像仓库 %s 不存在", mirror)
	}

	return s.saveDaemonConfig(config)
}

// SetRegistryMirrors 设置镜像仓库列表（覆盖原有配置）
func (s *DockerService) SetRegistryMirrors(mirrors []RegistryMirror) error {
	config, err := s.loadDaemonConfig()
	if err != nil {
		return err
	}

	registryMirrors := make([]string, 0, len(mirrors))
	insecureRegistries := make([]string, 0)

	for _, mirror := range mirrors {
		registryMirrors = append(registryMirrors, mirror.URL)
		if mirror.Insecure {
			insecureRegistries = append(insecureRegistries, mirror.URL)
		}
	}

	config.RegistryMirrors = registryMirrors
	config.InsecureRegistries = insecureRegistries

	return s.saveDaemonConfig(config)
}

// loadDaemonConfig 加载 daemon.json 配置
func (s *DockerService) loadDaemonConfig() (*DaemonConfig, error) {
	config := &DaemonConfig{}

	data, err := os.ReadFile(daemonConfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			return config, nil
		}
		return nil, fmt.Errorf("读取 daemon.json 失败: %w", err)
	}

	if len(data) > 0 {
		if err := json.Unmarshal(data, config); err != nil {
			return nil, fmt.Errorf("解析 daemon.json 失败: %w", err)
		}
	}

	return config, nil
}

// saveDaemonConfig 保存 daemon.json 配置
func (s *DockerService) saveDaemonConfig(config *DaemonConfig) error {
	dir := "/etc/docker"
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	tempFile := "/tmp/docker_daemon.json"
	if err := os.WriteFile(tempFile, data, 0644); err != nil {
		return fmt.Errorf("写入临时文件失败: %w", err)
	}

	cmd := exec.Command("sudo", "mv", tempFile, daemonConfigPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("移动配置文件失败: %w", err)
	}

	cmd = exec.Command("sudo", "chmod", "644", daemonConfigPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置文件权限失败: %w", err)
	}

	return nil
}
