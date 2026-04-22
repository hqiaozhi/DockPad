package compose

type logConsumer struct {
	content *string
}

func (lc *logConsumer) Log(containerName, message string) {
	*lc.content += message + "\n"
}

func (lc *logConsumer) Err(containerName, message string) {
	*lc.content += message + "\n"
}

func (lc *logConsumer) Status(container, msg string) {
}
