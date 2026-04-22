package compose

type ProjectState string

const (
	ProjectStateNone    ProjectState = "none"
	ProjectStateStopped ProjectState = "stopped"
	ProjectStateRunning ProjectState = "running"
)

var ErrProjectNotRunning = errProject("project is not running")
var ErrProjectNotStopped = errProject("project is not stopped")
var ErrProjectNotCreated = errProject("project has not been created")
var ErrProjectNotExists = errProject("project does not exist")

type errProject string

func (e errProject) Error() string {
	return string(e)
}

func containsNoResources(errMsg string) bool {
	return contains(errMsg, "no resources") || contains(errMsg, "no containers found") || contains(errMsg, "not found")
}

func contains(s, substr string) bool {
	if len(s) < len(substr) {
		return false
	}
	return containsSubstring(s, substr)
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}