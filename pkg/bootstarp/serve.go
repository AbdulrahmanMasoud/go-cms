package bootstarp

import (
	"github.com/AbdulrahmanMasoud/go-blog/pkg/config"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/html"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/routing"
)

func Serve() {
	config.Set()

	routing.Init()

	html.LoadTemplates(routing.GetRouter())

	routing.RegisterRoutes()

	routing.Serve()
}
