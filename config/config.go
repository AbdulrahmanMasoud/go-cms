package config

type Config struct {
	App    App
	Server Server
}

type Server struct {
	Port string
	Host string
}

type App struct {
	Name string
}
