package harness

import (
	"context"

	"golang.org/x/sync/errgroup"
)

func RunHarness(ctx context.Context) error {
	config, err := NewConfig("model.yml")
	if err != nil {
		return err
	}
	eg, ctx := errgroup.WithContext(ctx)
	configCtx := context.WithValue(ctx, "config", config)
	// eg.Go(func() error {
	// 	return singleResponse(configCtx)
	// })

	// eg.Go(func() error {
	// 	return multiTrun(configCtx)
	// })

	eg.Go(func() error {
		return HarnessYes(configCtx)
	})

	if err := eg.Wait(); err != nil {
		return err
	}
	return nil
}
