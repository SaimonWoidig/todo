package config

import (
	"fmt"

	"github.com/SaimonWoidig/todo/backend/pkg/meta"
)

type Config struct {
	Database DatabaseConfig `mapstructure:"database"`
	Server   ServerConfig   `mapstructure:"server"`
}

type DatabaseConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	DatabaseName string `mapstructure:"databaseName"`
	SSLMode      string `mapstructure:"sslMode"`
}

func (dbCfg DatabaseConfig) GetConnectionString() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s&application_name=%s",
		dbCfg.Username, dbCfg.Password, dbCfg.Host, dbCfg.Port, dbCfg.DatabaseName, dbCfg.SSLMode, meta.CompleteAppName(),
	)
}

type ServerConfig struct {
	Addr string `mapstructure:"addr"`
}
