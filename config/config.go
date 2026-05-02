package config

type Config struct {
	App    App
	Server Server
	DB     DB
}

type Server struct {
	Port string
	Host string
}

type App struct {
	Name string
}

type DB struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
}
