package images

import (
	"context"

	"DockPad/internal/service/docker"
)

type ImagesResponse struct {
	List []ImageItem
}

type ImageItem struct {
	Repository string
	Tag        string
	ImageID    string
	Size       string
	Created    string
}

func (i *Images) GetImages(ctx context.Context) (res *ImagesResponse, err error) {
	images, err := i.SVC.DockerService.ListImages(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]ImageItem, len(images))
	for idx := range images {
		list[idx] = ImageItem{
			Repository: images[idx].Repository,
			Tag:        images[idx].Tag,
			ImageID:    images[idx].ImageID,
			Size:       images[idx].Size,
			Created:    images[idx].Created,
		}
	}

	return &ImagesResponse{List: list}, nil
}

func (i *Images) GetImage(ctx context.Context, name string) (docker.ImageInspectResult, error) {
	return i.SVC.DockerService.InspectImage(ctx, name)
}

func (i *Images) PullImage(ctx context.Context, image string) error {
	return i.SVC.DockerService.PullImage(ctx, image)
}

func (i *Images) PullImageWithProgress(ctx context.Context, image string) error {
	return i.SVC.DockerService.PullImageWithProgress(ctx, image)
}

func (i *Images) GetPullProgress(image string) *docker.PullTask {
	return i.SVC.DockerService.GetPullProgress(image)
}

func (i *Images) CancelPull(image string) bool {
	return i.SVC.DockerService.CancelPull(image)
}

func (i *Images) PushImage(ctx context.Context, image string) error {
	return i.SVC.DockerService.PushImage(ctx, image)
}

func (i *Images) PushImageWithProgress(ctx context.Context, image string) error {
	return i.SVC.DockerService.PushImageWithProgress(ctx, image)
}

func (i *Images) GetPushProgress(image string) *docker.PushTask {
	return i.SVC.DockerService.GetPushProgress(image)
}

func (i *Images) CancelPush(image string) bool {
	return i.SVC.DockerService.CancelPush(image)
}

func (i *Images) RemoveImage(ctx context.Context, name string) error {
	return i.SVC.DockerService.RemoveImage(ctx, name)
}

func (i *Images) TagImage(ctx context.Context, source, target string) error {
	return i.SVC.DockerService.TagImage(ctx, source, target)
}

func (i *Images) SearchImage(ctx context.Context, repository string) (res []ImageSearchItem, err error) {
	results, err := i.SVC.DockerService.SearchRemoteImages(ctx, repository)
	if err != nil {
		return nil, err
	}

	list := make([]ImageSearchItem, len(results))
	for idx := range results {
		list[idx] = ImageSearchItem{
			Name:        results[idx].Name,
			StarCount:   results[idx].StarCount,
			IsOfficial:  results[idx].IsOfficial,
			Description: results[idx].Description,
		}
	}

	return list, nil
}

type ImageSearchItem struct {
	Name        string
	StarCount   int
	IsOfficial  bool
	Description string
}
