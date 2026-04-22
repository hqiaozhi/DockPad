package compose

type logConsumer struct {
	content *string
}

func (lc *logConsumer) Log(containerName, message string) {
	*lc.content += message
}

func (lc *logConsumer) Err(containerName, message string) {
	*lc.content += message
}

func (lc *logConsumer) Status(container, msg string) {
}
