package youtube

import (
	"context"

	"google.golang.org/api/option"
	yt "google.golang.org/api/youtube/v3"
	"golang.org/x/oauth2"
)

type Client struct {
	service *yt.Service
}

func NewClient(ctx context.Context, tokenSource oauth2.TokenSource) (*Client, error) {
	svc, err := yt.NewService(ctx, option.WithTokenSource(tokenSource))
	if err != nil {
		return nil, err
	}
	return &Client{service: svc}, nil
}

func (c *Client) Search(ctx context.Context, query string, maxResults int64) ([]Video, error) {
	call := c.service.Search.List([]string{"snippet"}).
		Q(query).
		MaxResults(maxResults).
		Type("video")

	resp, err := call.Context(ctx).Do()
	if err != nil {
		return nil, err
	}

	var videos []Video
	for _, item := range resp.Items {
		videos = append(videos, Video{
			ID:				item.Id.VideoId,
			Title:			item.Snippet.Title,
			Channel:		item.Snippet.ChannelTitle,
			Description:	item.Snippet.Description,
		})
	}
	return videos, nil
}
 
