package config

import (
	"io"
	"net/url"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	// PostgreSQL Configuration
	POSTGRES_HOST     string
	POSTGRES_PORT     string
	POSTGRES_USER     string
	POSTGRES_PASSWORD string
	POSTGRES_DB       string
	POSTGRES_SSLMODE  string

	// Redis Configuration
	REDIS_HOST      string
	REDIS_PORT      string
	REDIS_PASSWORD  string
	REDIS_DB        int
	REDIS_POOL_SIZE int

	// HTTP Server Configuration
	HTTP_PORT string

	// log/slog Configuration
	SLOG_LEVEL      string
	SLOG_FORMAT     string
	SLOG_ADD_SOURCE bool
	SLOG_OUTPUT     io.Writer
}

func (c *Config) Load() error {
	err := godotenv.Load(".env")
	if err != nil {
		return err
	}

	c.POSTGRES_HOST = os.Getenv("POSTGRES_HOST")
	c.POSTGRES_PORT = os.Getenv("POSTGRES_PORT")
	c.POSTGRES_USER = os.Getenv("POSTGRES_USER")
	c.POSTGRES_PASSWORD = os.Getenv("POSTGRES_PASSWORD")
	c.POSTGRES_DB = os.Getenv("POSTGRES_DB")
	c.POSTGRES_SSLMODE = os.Getenv("POSTGRES_SSLMODE")

	c.REDIS_HOST = os.Getenv("REDIS_HOST")
	c.REDIS_PORT = os.Getenv("REDIS_PORT")

	c.HTTP_PORT = os.Getenv("HTTP_PORT")

	return nil
}

func (c *Config) GetPostgresDSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.POSTGRES_USER, c.POSTGRES_PASSWORD),
		Host:   c.POSTGRES_HOST + ":" + c.POSTGRES_PORT,
		Path:   c.POSTGRES_DB,
	}

	q := u.Query()
	if sslmode := c.POSTGRES_SSLMODE; sslmode != "" {
		q.Set("sslmode", sslmode)
	}

	u.RawQuery = q.Encode()
	return u.String()
}
