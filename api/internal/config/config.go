package config

import (
	"errors"
	"fmt"
	"os"
)

type Config struct {
	User, Pass, Host, Port, DbName, ServerAddress string
	//  int
}

func New() (*Config, error) {
	user := os.Getenv("POSTGRES_USER")
	if user == "" {
		return nil, errors.New("pg user must be set")
	}
	pass := os.Getenv("POSTGRES_PASSWORD")
	if pass == "" {
		return nil, errors.New("pg pass must be set")
	}

	host := os.Getenv("PG_HOST")
	if pass == "" {
		return nil, errors.New("pg host must be set")
	}

	port := os.Getenv("PG_PORT")
	if port == "" {
		return nil, fmt.Errorf("port must be set")
	}

	dbName := os.Getenv("POSTGRES_DB")
	if pass == "" {
		return nil, errors.New("pg db name must be set")
	}

	serverAddress := os.Getenv("SERVER_ADDRESS")
	if pass == "" {
		return nil, errors.New("pg server address must be set")
	}

	return &Config{user, pass, host, port, dbName, serverAddress}, nil
}
