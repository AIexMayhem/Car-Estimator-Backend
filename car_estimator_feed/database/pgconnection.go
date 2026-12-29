package database

import (
	"database/sql"
	"fmt"
	"net/url"

	_ "github.com/lib/pq"
)

type Connection struct {
	db *sql.DB
}

type Config struct {
	Driver   string
	Addr     string
	User     string
	Password string
	DBName   string
}

func (conf *Config) getConnString(defaultConn bool) string {
	dbName := conf.DBName
	if defaultConn {
		dbName = ""
	}
	return (&url.URL{Scheme: conf.Driver, User: url.UserPassword(conf.User, conf.Password), Host: conf.Addr, Path: "/" + dbName, RawQuery: "sslmode=disable&connect_timeout=5"}).String()
}

func (c *Connection) Init(conf *Config) error {
	db, err := sql.Open(conf.Driver, conf.getConnString(false))
	if err != nil {
		return fmt.Errorf("invalid connection args: %w", err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	if err := db.Ping(); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}
	c.db = db
	return nil
}

func (c *Connection) Close() {
	if c.db != nil {
		c.db.Close()
	}
}

func (c *Connection) DB() *sql.DB {
	return c.db
}
