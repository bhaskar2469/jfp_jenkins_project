package commons

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

type DB struct {
	Core *sql.DB
	ORM  *gorm.DB
}

func applyPoolLimits(sqlDB *sql.DB) {
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)
}

func GetOLTPDB(cfg MySQLConfig) (*DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DB)

	sqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Error opening MySQL database: %v", err)
	}
	applyPoolLimits(sqlDB)

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Error connecting to MySQL database: %v", err)
	}

	goLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Error,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	gormConfig := &gorm.Config{
		Logger: goLogger,
	}

	ormDB, err := gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		log.Fatalf("Error initializing GORM with MySQL: %v", err)
	}

	if gormSQL, gerr := ormDB.DB(); gerr == nil {
		applyPoolLimits(gormSQL)
	}

	return &DB{Core: sqlDB, ORM: ormDB}, nil
}

func GetOLAPDB(cfg PostgresConfig) (*DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s search_path=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DB, cfg.Schema)

	sqlDB, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Error opening Postgres database: %v", err)
	}
	applyPoolLimits(sqlDB)

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Error connecting to Postgres database: %v", err)
	}

	goLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Error,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	gormConfig := &gorm.Config{
		Logger: goLogger,
	}

	ormDB, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		log.Fatalf("Error initializing GORM with Postgres: %v", err)
	}

	if gormSQL, gerr := ormDB.DB(); gerr == nil {
		applyPoolLimits(gormSQL)
	}

	return &DB{Core: sqlDB, ORM: ormDB}, nil
}
