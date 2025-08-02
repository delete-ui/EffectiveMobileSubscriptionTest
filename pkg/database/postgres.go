package postgres

import (
	"EffectiveMobileSubscriptionTest/internal/domain"
	"context"
	"database/sql"
	"fmt"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"log"
	"time"
)

type DataBase struct {
	db  *sql.DB
	cfg *domain.Postgres
}

func InitializeDatabase(ctx context.Context, cfg *domain.Postgres) (*DataBase, error) {

	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}

	for i := 0; i < 5; i++ {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err = db.PingContext(ctx)
		cancel()

		if err == nil {
			break
		}

		log.Printf("connection attempt %d failed: %v", i+1, err)
		time.Sleep(time.Duration(i+1) * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect after %d attempts (DSN: %s): %w",
			5, psqlInfo, err)
	}

	return &DataBase{db: db, cfg: cfg}, nil
}

func (s *DataBase) ApplyMigrations(migrationsPath string) error {

	driver, err := postgres.WithInstance(s.db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("create driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", migrationsPath),
		"postgres", driver)
	if err != nil {
		return fmt.Errorf("create migrate instance: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("apply migrations: %w", err)
	}

	version, dirty, err := m.Version()
	if err != nil && err != migrate.ErrNilVersion {
		return fmt.Errorf("get migration version: %w", err)
	}

	log.Printf("Migrations applied successfully. Current version: %d, dirty: %v", version, dirty)

	return nil
}

func (s *DataBase) Close() error {

	if err := s.db.Close(); err != nil {
		return err
	}

	log.Print("Database connection closed")
	return nil
}

func (s *DataBase) HealthCheck(ctx context.Context) error {

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := s.db.PingContext(ctx); err != nil {
		return err
	}

	return nil
}

func (s *DataBase) GetDB() *sql.DB {
	return s.db
}
