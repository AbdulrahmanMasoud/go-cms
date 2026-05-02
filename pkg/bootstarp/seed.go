package bootstarp

import (
	"github.com/AbdulrahmanMasoud/go-blog/internal/database/migration"
	"github.com/AbdulrahmanMasoud/go-blog/internal/database/seeder"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/config"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/database"
)

func Seed() {
	config.Set()
	database.Connect()
	migration.Migrate()
	seeder.Seed()
}
