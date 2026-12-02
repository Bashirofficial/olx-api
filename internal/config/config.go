package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Capital 'C' in 'Config' makes it exported and accessible from other packages ie it makes it public. If it were lowercase, it would be unexported and only accessible within the same package.
type Config struct {
	Port       string
	Env        string
	DatabseUrl string
}

// Config is return type for MustLoad function. It is a struct that holds the configuration values for the application. The fields of the struct are exported (public) because they start with an uppercase letter, which allows them to be accessed from other packages. The MustLoad function is responsible for loading the configuration values from environment variables and returning a Config struct populated with those values.
func MustLoad() Config {
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT is required")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("ENV is required")
	}

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		panic("DATABASE_URL is required")
	}
	return Config{
		Port:       port,
		Env:        env,
		DatabseUrl: dbUrl,
	}
}
