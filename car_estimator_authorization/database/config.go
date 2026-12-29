package database

import (
	"net/url"
)

type Config struct {
	Driver   string
	Addr     string
	User     string
	Password string
	DBName   string
}

func (conf *Config) GetPgConnString(defaultConn bool) string {
	dbName := conf.DBName
	if defaultConn {
		dbName = ""
	}

	return (&url.URL{Scheme: conf.Driver, User: url.UserPassword(conf.User, conf.Password), Host: conf.Addr, Path: "/" + dbName, RawQuery: "sslmode=disable&connect_timeout=5"}).String()
}

func (conf *Config) GetRedisConnString() string {
	return (&url.URL{Scheme: conf.Driver, User: url.UserPassword("", conf.Password), Host: conf.Addr, Path: "/" + conf.DBName}).String()
}
