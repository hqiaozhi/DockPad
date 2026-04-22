package docker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/moby/moby/client"
)

func (s *DockerService) ListImages(ctx context.Context) ([]ImagesRes, error) {
	var resp []ImagesRes

	images, err := s.Client.ImageList(ctx, client.ImageListOptions{})
	if err != nil {
		return nil, err
	}
	for _, img := range images.Items {
		imageID := strings.TrimPrefix(img.ID, "sha256:")[:12]

		if len(img.RepoTags) == 0 {
			continue
		}

		for _, repotag := range img.RepoTags {
			parts := strings.Split(repotag, ":")
			var name, tag string
			if len(parts) >= 2 {
				name = strings.Join(parts[:len(parts)-1], ":")
				tag = parts[len(parts)-1]
			} else {
				name = repotag
				tag = "latest"
			}

			if tag == "" || name == "" {
				continue
			}

			var sizeStr string
			if img.Size >= 1000*1000*1000 {
				sizeStr = fmt.Sprintf("%.1fGB", float64(img.Size)/(1000*1000*1000))
			} else {
				sizeStr = fmt.Sprintf("%dMB", int(float64(img.Size)/(1000*1000)+0.5))
			}
			createdTime := time.Unix(img.Created, 0).Format("2006-01-02 15:04:05")

			resp = append(resp, ImagesRes{
				Repository: name,
				ImageID:    imageID,
				Tag:        tag,
				Size:       sizeStr,
				Created:    createdTime,
			})
		}
	}
	return resp, nil
}

// PullImage 拉取镜像
func (s *DockerService) PullImage(ctx context.Context, imageName string) error {
	_, err := s.Client.ImagePull(ctx, imageName, client.ImagePullOptions{})
	return err
}

// PushImage 推送镜像
func (s *DockerService) PushImage(ctx context.Context, imageName string) error {
	_, err := s.Client.ImagePush(ctx, imageName, client.ImagePushOptions{})
	return err
}

// RemoveImage 删除镜像
func (s *DockerService) RemoveImage(ctx context.Context, imageName string) error {
	_, err := s.Client.ImageRemove(ctx, imageName, client.ImageRemoveOptions{Force: true})
	return err
}

// InspectImage 查看镜像详情
func (s *DockerService) InspectImage(ctx context.Context, imageName string) (map[string]interface{}, error) {
	img, err := s.Client.ImageInspect(ctx, imageName)
	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"id":           img.ID,
		"repo_tags":    img.RepoTags,
		"repo_digests": img.RepoDigests,
		"comment":      img.Comment,
		"created":      img.Created,
		"author":       img.Author,
		"config":       img.Config,
		"architecture": img.Architecture,
		"variant":      img.Variant,
		"os":           img.Os,
		"os_version":   img.OsVersion,
		"size":         img.Size,
		"graph_driver": img.GraphDriver,
		"root_fs":      img.RootFS,
		"metadata":     img.Metadata,
		"descriptor":   img.Descriptor,
	}

	return result, nil
}

// TagImage 为镜像打标签
func (s *DockerService) TagImage(ctx context.Context, source, target string) error {
	_, err := s.Client.ImageTag(ctx, client.ImageTagOptions{Source: source, Target: target})
	return err
}

// SearchRemoteImages 搜索远程仓库镜像
func (s *DockerService) SearchRemoteImages(ctx context.Context, repository string) ([]SearchImageRes, error) {
	if repository == "" {
		return nil, nil
	}

	searchResults, err := s.Client.ImageSearch(ctx, repository, client.ImageSearchOptions{})
	if err != nil {
		return nil, err
	}

	var resp []SearchImageRes
	for _, result := range searchResults.Items {
		resp = append(resp, SearchImageRes{
			Name:        result.Name,
			StarCount:   result.StarCount,
			IsOfficial:  result.IsOfficial,
			Description: result.Description,
		})
	}
	return resp, nil
}
