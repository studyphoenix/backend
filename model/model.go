package model

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/studyphoenix/backend/config"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DBConnector struct {
	DB     *gorm.DB
	Config *config.Config
}

var ctx = context.Background()

func Init(prod bool, conf *config.Config) *DBConnector {
	var gormConf gorm.Config
	if prod {
		gormConf = gorm.Config{
			TranslateError: true,
		}
	} else {
		gormConf = gorm.Config{
			Logger:         logger.Default.LogMode(logger.Info),
			TranslateError: true,
		}
	}

	db, err := gorm.Open(sqlite.Open(filepath.Join((*conf).Datadir, "studyphoenix.db")), &gormConf)
	if err != nil {
		log.Fatal("[DB] Failed to connect to DB with error", err)
	}

	os.Mkdir(filepath.Join((*conf).Datadir, "assets"), 740)

	// FIXME: Only used if using sqlite db
	db.Exec("PRAGMA foreign_keys = ON")

	db.AutoMigrate(&User{})
	db.AutoMigrate(&Subtopic{})
	db.AutoMigrate(&Subject{})
	db.AutoMigrate(&Asset{})
	db.AutoMigrate(&Chat{})
	db.AutoMigrate(&LogEvent{})
	db.AutoMigrate(&ChatMessage{})
	db.AutoMigrate(&Flashcard{})
	db.AutoMigrate(&Settings{})

	return &DBConnector{
		DB:     db,
		Config: conf,
	}
}

func dereferenceOrDefault[T any](val *T, defaultValue T) T {
	if val != nil {
		return *val
	} else {
		return defaultValue
	}
}
