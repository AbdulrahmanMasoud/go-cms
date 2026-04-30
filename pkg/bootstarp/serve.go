package bootstarp

import (
	"github.com/AbdulrahmanMasoud/go-blog/pkg/config"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/routing"
)

func Serve() {
	config.Set()

	routing.Init()

	routing.RegisterRoutes()

	routing.Serve()
}
