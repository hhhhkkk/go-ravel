package ginapi

import (
	"context"
	"fmt"

	queue "github.com/hhhhkkk/goravel/internal/ginapi/service/service"
	"golang.org/x/sync/errgroup"
)



type HelloWorld struct{
	BeforeEnd func()
}

func NewHelloWorld() *HelloWorld {
	return &HelloWorld{
		BeforeEnd: func() {
			fmt.Println("job close")
		},
	}
}

func (h HelloWorld) Start(ctx context.Context) error {

	fmt.Println("start job")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var eg errgroup.Group

	eg.Go(func() error {
		<-ctx.Done()
		return ctx.Err()
	})

	eg.Go(func() error {
		q := queue.New(3)

		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			data,err := q.Pop(ctx)
			if err != nil {
				return nil
			}
			fmt.Printf("data is %s\n", data.Value)
		}
	})

	err := eg.Wait()
	h.BeforeEnd()
	return err
}
