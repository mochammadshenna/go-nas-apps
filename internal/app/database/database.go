package database

import (
    "context"
    "database/sql"
    "fmt"
    "log"

    "go-nas-apps/internal/util/common"

    _ "github.com/lib/pq"
)

// Q interface for query operations using database/sql
type Q interface {
    QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
    QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
    ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
    BeginTx(ctx context.Context, txOptions *sql.TxOptions) (*sql.Tx, error)
}

// SQLDB wraps *sql.DB and implements Q interface
type SQLDB struct {
    *sql.DB
}

func (d *SQLDB) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
    return d.DB.QueryContext(ctx, query, args...)
}

func (d *SQLDB) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
    return d.DB.QueryRowContext(ctx, query, args...)
}

func (d *SQLDB) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
    return d.DB.ExecContext(ctx, query, args...)
}

func (d *SQLDB) BeginTx(ctx context.Context, txOptions *sql.TxOptions) (*sql.Tx, error) {
    return d.DB.BeginTx(ctx, txOptions)
}

// NewDB creates a new PostgreSQL database connection
func NewDB() Q {
    host := common.GetEnv("DB_HOST", "localhost")
    port := common.GetEnv("DB_PORT", "5432")
    user := common.GetEnv("DB_USER", "nasuser")
    password := common.GetEnv("DB_PASS", "secret")
    dbname := common.GetEnv("DB_NAME", "go_nas")
    sslmode := common.GetEnv("DB_SSLMODE", "disable")

    connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
        host, port, user, password, dbname, sslmode)

    db, err := sql.Open("postgres", connStr)
    if err != nil {
        log.Fatalf("Unable to open database: %v", err)
    }

    // Test the connection
    if err := db.PingContext(context.Background()); err != nil {
        log.Fatalf("Unable to ping database: %v", err)
    }

    log.Println("Database connected successfully")
    return &SQLDB{DB: db}
}

// RedisDB placeholder
type RedisDB struct{}

func NewRedisDB() *RedisDB {
    return &RedisDB{}
}
