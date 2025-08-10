package postgres

import (
	"fmt"

	_ "github.com/jackc/pgx"
	"github.com/jmoiron/sqlx"
)

func NewConn(cfg Config) (*sqlx.DB, error) {

	psqlconn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DB_HOST,
		cfg.DB_PORT,
		cfg.USER,
		cfg.PASSWORD,
		cfg.DB_NAME)
	db, err := sqlx.Connect("postgres", psqlconn)

	if err != nil {
		return nil, err
	}

	return db, nil
}
