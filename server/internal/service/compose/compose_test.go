package compose

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func setupTestProject(t *testing.T, name string) string {
	homeDir, _ := os.UserHomeDir()
	testDir := filepath.Join(homeDir, ".dockpad", "compose", name)
	err := os.MkdirAll(testDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create test dir: %v", err)
	}

	yamlContent := `services:
  web:
    image: nginx:alpine
    ports:
      - "8080:80"
`
	yamlPath := filepath.Join(testDir, "docker-compose.yml")
	err = os.WriteFile(yamlPath, []byte(yamlContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write yaml: %v", err)
	}

	return yamlPath
}

func cleanupTestProject(t *testing.T, name string) {
	homeDir, _ := os.UserHomeDir()
	testDir := filepath.Join(homeDir, ".dockpad", "compose", name)
	if err := os.RemoveAll(testDir); err != nil {
		t.Logf("Failed to remove test dir: %v", err)
	}
}

func TestGetProjectName(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	yamlPath := setupTestProject(t, "test-get-name")
	defer cleanupTestProject(t, "test-get-name")

	projectName, fullPath, err := svc.getProjectName(ctx, "", yamlPath)
	if err != nil {
		t.Fatalf("getProjectName failed: %v", err)
	}

	if projectName == "" {
		t.Error("projectName should not be empty")
	}

	if fullPath != yamlPath {
		t.Errorf("fullPath = %s, want %s", fullPath, yamlPath)
	}
}

func TestGetProjectState(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	yamlPath := setupTestProject(t, "test-get-state")
	defer cleanupTestProject(t, "test-get-state")

	state, err := svc.getProjectState(ctx, "", yamlPath)
	if err != nil {
		t.Fatalf("getProjectState failed: %v", err)
	}

	if state != ProjectStateStopped {
		t.Errorf("state = %s, want %s", state, ProjectStateStopped)
	}
}

func TestCreateProject(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	req := CreateProjectReq{
		DirPath: "test-create",
		Content: "services:\n  web:\n    image: nginx:alpine\n",
		Start:   false,
	}

	res, err := svc.CreateProject(ctx, req)
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}

	if res.Name == "" {
		t.Error("project name should not be empty")
	}

	if res.Started {
		t.Error("project should not be started")
	}

	defer cleanupTestProject(t, "test-create")
}

func TestCreateAndStartProject(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	req := CreateProjectReq{
		DirPath: "test-create-start",
		Content: "services:\n  web:\n    image: nginx:alpine\n",
		Start:   true,
	}

	res, err := svc.CreateProject(ctx, req)
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}

	if !res.Started {
		t.Error("project should be started")
	}

	state, _ := svc.getProjectState(ctx, res.Name, res.YamlPath)
	if state != ProjectStateRunning {
		t.Errorf("state = %s, want %s", state, ProjectStateRunning)
	}

	if err := svc.DownProject(ctx, res.Name, res.YamlPath); err != nil {
		t.Logf("DownProject failed: %v", err)
	}
	defer cleanupTestProject(t, "test-create-start")
}

func TestStartProjectNoContainer(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	yamlPath := setupTestProject(t, "test-start-no-container")
	defer cleanupTestProject(t, "test-start-no-container")

	err := svc.StartProject(ctx, "test-start-no-container", yamlPath)
	if err == nil {
		t.Error("StartProject should fail when no container exists")
	}
}

func TestStopProjectStateValidation(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	yamlPath := setupTestProject(t, "test-stop-validation")
	defer cleanupTestProject(t, "test-stop-validation")

	err := svc.StopProject(ctx, "test-stop-validation", yamlPath)
	if err != ErrProjectNotRunning {
		t.Errorf("StopProject error = %v, want %v", err, ErrProjectNotRunning)
	}
}

func TestUpDownFlow(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	yamlPath := setupTestProject(t, "test-up-down")
	defer cleanupTestProject(t, "test-up-down")

	err := svc.UpProject(ctx, yamlPath)
	if err != nil {
		t.Fatalf("UpProject failed: %v", err)
	}

	state, _ := svc.getProjectState(ctx, "", yamlPath)
	if state != ProjectStateRunning {
		t.Errorf("state = %s, want %s", state, ProjectStateRunning)
	}

	err = svc.DownProject(ctx, "test-up-down", yamlPath)
	if err != nil {
		t.Fatalf("DownProject failed: %v", err)
	}

	state, _ = svc.getProjectState(ctx, "", yamlPath)
	if state != ProjectStateStopped {
		t.Errorf("state = %s, want %s", state, ProjectStateStopped)
	}
}

func TestStopStartFlow(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	yamlPath := setupTestProject(t, "test-stop-start")
	defer cleanupTestProject(t, "test-stop-start")

	if err := svc.UpProject(ctx, yamlPath); err != nil {
		t.Fatalf("UpProject failed: %v", err)
	}
	state, _ := svc.getProjectState(ctx, "", yamlPath)
	if state != ProjectStateRunning {
		t.Fatalf("up failed, state = %s", state)
	}

	err := svc.StopProject(ctx, "test-stop-start", yamlPath)
	if err != nil {
		t.Fatalf("StopProject failed: %v", err)
	}

	state, _ = svc.getProjectState(ctx, "", yamlPath)
	if state != ProjectStateStopped {
		t.Errorf("state = %s, want %s", state, ProjectStateStopped)
	}

	err = svc.StartProject(ctx, "test-stop-start", yamlPath)
	if err != nil {
		t.Fatalf("StartProject failed: %v", err)
	}

	state, _ = svc.getProjectState(ctx, "", yamlPath)
	if state != ProjectStateRunning {
		t.Errorf("state = %s, want %s", state, ProjectStateRunning)
	}

	if err := svc.DownProject(ctx, "test-stop-start", yamlPath); err != nil {
		t.Logf("DownProject failed: %v", err)
	}
}

func TestRestartProject(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	yamlPath := setupTestProject(t, "test-restart")
	defer cleanupTestProject(t, "test-restart")

	if err := svc.UpProject(ctx, yamlPath); err != nil {
		t.Fatalf("UpProject failed: %v", err)
	}
	defer func() {
		if err := svc.DownProject(ctx, "test-restart", yamlPath); err != nil {
			t.Logf("DownProject failed: %v", err)
		}
	}()

	err := svc.RestartProject(ctx, "test-restart", yamlPath)
	if err != nil {
		t.Fatalf("RestartProject failed: %v", err)
	}
}

func TestRemoveProject(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	req := CreateProjectReq{
		DirPath: "test-remove",
		Content: "services:\n  web:\n    image: nginx:alpine\n",
	}
	if _, err := svc.CreateProject(ctx, req); err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}

	err := svc.RemoveProject(ctx, "test-remove", "")
	if err != nil {
		t.Fatalf("RemoveProject failed: %v", err)
	}

	homeDir, _ := os.UserHomeDir()
	testDir := filepath.Join(homeDir, ".dockpad", "compose", "test-remove")
	if _, err := os.Stat(testDir); !os.IsNotExist(err) {
		t.Error("project directory should be removed")
	}
}

func TestValidateYaml(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	yamlPath := setupTestProject(t, "test-validate")
	defer cleanupTestProject(t, "test-validate")

	res, err := svc.ValidateYaml(ctx, yamlPath)
	if err != nil {
		t.Fatalf("ValidateYaml failed: %v", err)
	}

	if !res.Valid {
		t.Error("yaml should be valid")
	}
}

func TestValidateYamlContent(t *testing.T) {
	ctx := context.Background()
	svc := New(ctx, "", nil)

	invalidContent := "services:\n  web:\n    image: [invalid"
	res, err := svc.ValidateYamlContent(ctx, invalidContent)
	if err == nil {
		if res.Valid {
			t.Error("invalid yaml should not be valid")
		}
	}

	validContent := "services:\n  web:\n    image: nginx:alpine\n"
	res, err = svc.ValidateYamlContent(ctx, validContent)
	if err != nil {
		t.Fatalf("ValidateYamlContent failed: %v", err)
	}
	if !res.Valid {
		t.Error("valid yaml should be valid")
	}
}
