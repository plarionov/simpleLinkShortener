package config

import "os"

type Config struct {
	HTTPPort        string
	DBConnectionURI string
}

func NewConfig() Config {
	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "8265"
	}
	dbConnectionURI := os.Getenv("DB_CONNECTION_URI")
	if dbConnectionURI == "" {
		panic("DB_CONNECTION_URI is not set")
	}
	return Config{
		HTTPPort:        httpPort,
		DBConnectionURI: dbConnectionURI,
	}
}
