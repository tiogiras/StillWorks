package database

import (
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type UnityRelease struct {
	gorm.Model
	Version     string `gorm:"unique"`
	ReleaseDate string
	Url         string
	IsLTS       bool
}

type Setting struct {
	Key   string `gorm:"primaryKey"`
	Value string
}

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("stillworks.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Konnte Datenbank nicht öffnen:", err)
	}

	err = DB.AutoMigrate(&UnityRelease{}, &Setting{})
	if err != nil {
		log.Printf("Fehler bei der Datenbank-Migration: %v", err)
	}
}
