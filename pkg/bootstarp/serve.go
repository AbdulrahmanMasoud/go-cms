package bootstarp

import (
	"github.com/AbdulrahmanMasoud/go-blog/pkg/config"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/database"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/html"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/routing"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/static"
)

func Serve() {
	config.Set()

	database.Connect()

	routing.Init()

	static.LoadStatic(routing.GetRouter())

	html.LoadTemplates(routing.GetRouter())

	routing.RegisterRoutes()

	routing.Serve()
}
