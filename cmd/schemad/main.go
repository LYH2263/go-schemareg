// Command schemad 启动 Schema 注册中心管理服务，默认监听 :8092。
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/LYH2263/go-schemareg"
	"github.com/LYH2263/go-schemareg/internal/api"
	"github.com/LYH2263/go-schemareg/internal/compat"
)

func main() {
	addr := flag.String("addr", ":8092", "HTTP 监听地址")
	web := flag.String("web", "web", "静态管理页目录")
	persist := flag.String("persist", "", "schema 快照 JSON 路径（可选）")
	compatMode := flag.String("compat", "backward", "默认兼容模式：backward/forward/both")
	flag.Parse()

	mode := compat.ParseMode(*compatMode)
	if mode == compat.ModeNone {
		mode = schemareg.CompatBackward
	}
	opts := []schemareg.Option{
		schemareg.WithDefaultCompat(mode),
	}
	if *persist != "" {
		opts = append(opts, schemareg.WithPersistPath(*persist))
	}

	reg := schemareg.New(opts...)
	defer reg.Close()

	srv := api.New(reg, api.Options{WebDir: *web, AllowCORS: true})
	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("schemad 监听 %s", *addr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch
	_ = httpSrv.Close()
}
