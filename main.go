package main

import (
	"github.com/AbdulrahmanMasoud/go-blog/cmd"
)

func main() {
	cmd.Execute()
}

// func serve() {
// 	configs := loadConfig()

// 	r := gin.Default()

// 	r.GET("/ping", func(c *gin.Context) {
// 		c.JSON(http.StatusOK, gin.H{
// 			"message": viper.Get("app.name"),
// 		})
// 	})

// 	// Start server on port 8080 (default)
// 	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
// 	if err := r.Run(fmt.Sprintf("%s:%s", configs.Server.Host, configs.Server.Port)); err != nil {
// 		log.Fatalf("failed to run server: %v", err)
// 	}
// }

// func loadConfig() config.Config {
// 	viper.SetConfigName("config")
// 	viper.SetConfigType("yml")
// 	viper.AddConfigPath("config")
// 	err := viper.ReadInConfig()
// 	if err != nil {
// 		log.Fatalf("failed to read config: %v", err)
// 	}

// 	var configs config.Config

// 	err = viper.Unmarshal(&configs)

// 	if err != nil {
// 		log.Fatalf("failed to unmarshal config: %v", err)
// 	}

// 	return configs
// }
