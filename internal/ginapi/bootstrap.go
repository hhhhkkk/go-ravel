package ginapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hhhhkkk/goravel/internal/ginapi/admin"
	"golang.org/x/sync/errgroup"
)

const APP_NAME = "goravel"

type IWebServer interface {
	RegistryRoute(gin *gin.Engine)
}

type IJob interface {
	Start(ctx context.Context)
}


type GinApiEngine struct {
	engine     *gin.Engine
	serverList []IWebServer
	addr string
}

func newEngine() *GinApiEngine {
	defaultEngine := gin.Default()
	engine := &GinApiEngine{
		engine:     defaultEngine,
		addr: "127.0.0.1:8081",
		serverList: make([]IWebServer, 0),
	}
	engine.serverList = append(engine.serverList, []IWebServer{
		admin.NewRouter(),
	}...)
	return engine
}

func Run(ctx context.Context) error {
	engine := newEngine()
	// 住着路由
	for _, k := range engine.serverList{
		k.RegistryRoute(engine.engine)
	}

	srv := &http.Server{
		Addr: engine.addr,
		Handler: engine.engine,
	}
	eg, egCtx := errgroup.WithContext(ctx)

	// 关闭：信号到达 或 启动失败，都从这里退出
	eg.Go(func() error {
		<-egCtx.Done()
		// 超时从这一刻开始；从 Background 派生，因为 egCtx 可能已取消
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	})

	// 启动：阻塞到 listener 关闭
	eg.Go(func() error {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Println("ctx close")
			return err
		}
		return nil // ErrServerClosed 是正常关闭
	})

	// 启动 job 服务
	eg.Go(func() error {
		helloworld := NewHelloWorld()
		return helloworld.Start(ctx)
	})

	if err := eg.Wait(); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
