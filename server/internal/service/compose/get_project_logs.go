package compose

import (
	"context"
	"strconv"

	"github.com/docker/compose/v5/pkg/api"
)

func (c *ComposeService) GetProjectLogs(ctx context.Context, name string, tail int, since string) (string, error) {
	var logContent string
	consumer := &logConsumer{content: &logContent}

	logOptions := api.LogOptions{}
	if tail > 0 {
		logOptions.Tail = strconv.Itoa(tail)
	}
	if since != "" {
		logOptions.Since = since
	}

	err := c.ComposeClient.Logs(ctx, name, consumer, logOptions)
	if err != nil {
		return "", err
	}

	return logContent, nil
}