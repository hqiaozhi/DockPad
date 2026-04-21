package docker

import (
	"context"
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

func (d *Docker) GetImages(ctx context.Context) (res *ImagesResponse, err error) {
	images, err := d.SVC.DockerService.ListImages(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]ImageItem, len(images))
	for i := 0; i < len(images); i++ {
		list[i] = ImageItem{
			Repository: images[i].Repository,
			Tag:        images[i].Tag,
			ImageID:    images[i].ImageID,
			Size:       images[i].Size,
			Created:    images[i].Created,
		}
	}

	return &ImagesResponse{List: list}, nil
}

func (d *Docker) GetImage(ctx context.Context, name string) (res *ImageItem, err error) {
	image, err := d.SVC.DockerService.InspectImage(ctx, name)
	if err != nil {
		return nil, err
	}

	return &ImageItem{
		Repository: image.Repository,
		Tag:        image.Tag,
		ImageID:    image.ImageID,
		Size:       image.Size,
		Created:    image.Created,
	}, nil
}

func (d *Docker) PullImage(ctx context.Context, image string) error {
	return d.SVC.DockerService.PullImage(ctx, image)
}

func (d *Docker) PushImage(ctx context.Context, image string) error {
	return d.SVC.DockerService.PushImage(ctx, image)
}

func (d *Docker) RemoveImage(ctx context.Context, name string) error {
	return d.SVC.DockerService.RemoveImage(ctx, name)
}

func (d *Docker) TagImage(ctx context.Context, source, target string) error {
	return d.SVC.DockerService.TagImage(ctx, source, target)
}

func (d *Docker) SearchImage(ctx context.Context, repository string) (res []ImageSearchItem, err error) {
	results, err := d.SVC.DockerService.SearchRemoteImages(ctx, repository)
	if err != nil {
		return nil, err
	}

	list := make([]ImageSearchItem, len(results))
	for i := 0; i < len(results); i++ {
		list[i] = ImageSearchItem{
			Name:        results[i].Name,
			StarCount:   results[i].StarCount,
			IsOfficial:  results[i].IsOfficial,
			Description: results[i].Description,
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
