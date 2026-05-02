package bootstarp

import (
	"github.com/AbdulrahmanMasoud/go-blog/internal/database/migration"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/config"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/database"
)

func Migrate() {
	config.Set()
	database.Connect()
	migration.Migrate()
}
