package dockerservice

func (d *DockerService) StartDockerService() error {
	return d.SVC.DockerService.StartDockerService()
}

func (d *DockerService) StopDockerService() error {
	return d.SVC.DockerService.StopDockerService()
}

func (d *DockerService) RestartDockerService() error {
	return d.SVC.DockerService.RestartDockerService()
}

func (d *DockerService) GetDockerServiceStatus() (status string, err error) {
	return d.SVC.DockerService.CheckDockerServiceStatus()
}