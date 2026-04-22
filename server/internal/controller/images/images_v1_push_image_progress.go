package images

import (
	"context"

	v1 "DockPad/api/images/v1"
)

func (c *ControllerV1) StartPushImageStream(ctx context.Context, req *v1.PushProgressReq) (res *v1.PushImageRes, err error) {
	err = c.logic.PushImageWithProgress(ctx, req.Image)
	if err != nil {
		return nil, err
	}
	return &v1.PushImageRes{}, nil
}

func (c *ControllerV1) GetPushImageProgress(ctx context.Context, req *v1.GetPushProgressReq) (res *v1.GetPushProgressRes, err error) {
	task := c.logic.GetPushProgress(req.Image)
	if task == nil {
		return &v1.GetPushProgressRes{Status: "not_found"}, nil
	}

	progress := make([]v1.PushProgressItem, len(task.Progress))
	for i, p := range task.Progress {
		progress[i] = v1.PushProgressItem{
			ID:       p.ID,
			Status:   p.Status,
			Progress: p.Progress,
			Error:    p.Error,
		}
	}

	return &v1.GetPushProgressRes{
		Status:   task.Status,
		Error:    task.Error,
		Done:     task.Done,
		Progress: progress,
	}, nil
}

func (c *ControllerV1) CancelPushImage(ctx context.Context, req *v1.CancelPushReq) (res *v1.CancelPushRes, err error) {
	success := c.logic.CancelPush(req.Image)
	return &v1.CancelPushRes{Success: success}, nil
}
