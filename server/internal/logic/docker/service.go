package docker

func (d *Docker) StartDockerService() error {
	return d.SVC.DockerService.StartDockerService()
}

func (d *Docker) StopDockerService() error {
	return d.SVC.DockerService.StopDockerService()
}

func (d *Docker) RestartDockerService() error {
	return d.SVC.DockerService.RestartDockerService()
}

func (d *Docker) GetDockerServiceStatus() (status string, err error) {
	return d.SVC.DockerService.CheckDockerServiceStatus()
}
