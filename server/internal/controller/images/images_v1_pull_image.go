package images

import (
	"context"

	v1 "DockPad/api/images/v1"
)

func (c *ControllerV1) PullImage(ctx context.Context, req *v1.PullImageReq) (res *v1.PullImageRes, err error) {
	err = c.logic.PullImage(ctx, req.Image)
	return
}

func (c *ControllerV1) StartPull(ctx context.Context, req *v1.StartPullReq) (res *v1.StartPullRes, err error) {
	err = c.logic.PullImageWithProgress(ctx, req.Image)
	if err != nil {
		return nil, err
	}
	return &v1.StartPullRes{}, nil
}

func (c *ControllerV1) GetPullProgress(ctx context.Context, req *v1.GetPullProgressReq) (res *v1.GetPullProgressRes, err error) {
	task := c.logic.GetPullProgress(req.Image)
	if task == nil {
		return &v1.GetPullProgressRes{Status: "not_found"}, nil
	}

	progress := make([]v1.PullProgressItem, len(task.Progress))
	for i, p := range task.Progress {
		progress[i] = v1.PullProgressItem{
			ID:             p.ID,
			Status:         p.Status,
			Progress:       p.Progress,
			ProgressDetail: v1.ProgressDetail{Current: p.ProgressDetail.Current, Total: p.ProgressDetail.Total},
			Error:          p.Error,
		}
	}

	return &v1.GetPullProgressRes{
		Status:   task.Status,
		Error:    task.Error,
		Done:     task.Done,
		Progress: progress,
	}, nil
}

func (c *ControllerV1) CancelPull(ctx context.Context, req *v1.CancelPullReq) (res *v1.CancelPullRes, err error) {
	success := c.logic.CancelPull(req.Image)
	return &v1.CancelPullRes{Success: success}, nil
}
