package index

import (
	"context"
	"fmt"

	"github.com/hhhhkkk/goravel/internal/ginapi/service/dto"
	queue "github.com/hhhhkkk/goravel/internal/ginapi/service/service"
)

type IIndexService interface {
	Index(ctx context.Context, dto dto.IndexDto) string
}

type IndexService struct {}

func (s *IndexService) Index(ctx context.Context, dto dto.IndexDto) string {
	data := fmt.Sprintf("Hello World, %s", dto.Name)
	go func () {
		ctx := context.Background()
		q := queue.New(3)
		q.Push(ctx, queue.QueueData{
			Value: data,
		})
	}()
	return data
}
