package youtube

import "context"

type Service interface {
	Search(ctx context.Context, query string, maxResults int64) ([]Video, error)
}
