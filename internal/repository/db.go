package repository

import (
	"database/sql"
	"embed"
	"fmt"
	"log/slog"

	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type DB struct {
	log  *slog.Logger
	conn *sql.DB
}

func New(log *slog.Logger, conn string) (*DB, error) {
	db, err := sql.Open("postgres", conn)
	if err != nil {
		log.Error("не удалось открыть базу данных", "conn", conn, "error", err)
		return nil, err
	}

	if err = db.Ping(); err != nil {
		log.Error("не удалось подключиться к базе данных", "conn", conn, "error", err)
		return nil, err
	}

	log.Debug("база данных успешно подключена")

	dbInstance := &DB{
		log:  log,
		conn: db,
	}

	if err = dbInstance.migrate(); err != nil {
		log.Error("не удалось выполнить миграции", "error", err)
		return nil, err
	}

	return dbInstance, nil
}

func (db *DB) migrate() error {
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("не удалось прочитать папку с миграциями: %w", err)
	}

	if len(entries) == 0 {
		db.log.Warn("нет миграций для выполнения")
		return nil
	}

	goose.SetBaseFS(migrationsFS)

	if err = goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("не удалось установить диалект: %w", err)
	}

	currentVersion, err := goose.GetDBVersion(db.conn)
	if err != nil {
		db.log.Warn("не удалось получить текущую версию БД", "error", err)
	}

	db.log.Info("начинаем выполнение миграций", "current_version", currentVersion)

	if err = goose.Up(db.conn, "migrations"); err != nil {
		return fmt.Errorf("не удалось выполнить миграции: %w", err)
	}

	newVersion, _ := goose.GetDBVersion(db.conn)
	db.log.Info("миграции успешно выполнены", "new_version", newVersion)

	return nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}
