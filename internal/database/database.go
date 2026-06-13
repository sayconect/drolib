package database

import (
	"drolib/internal/models"
	"fmt"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func GetDB() *gorm.DB {
	sqliteDB := os.Getenv("SQLITE_DB_PATH")
	fmt.Println(sqliteDB)
	db, err := gorm.Open(sqlite.Open(sqliteDB), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	}) //Q? TODO: create sqlite in case if it is not created?
	if err != nil {
		panic("failed to connect database")
		// os.Exit(0)
	}
	err = db.AutoMigrate(&models.Category{}, &models.Publisher{}, &models.Author{}, &models.Book{}, &models.User{})
	if err != nil {
		panic("failed to migrate database")
	}
	// log.("Database Migration -DONE")
	fmt.Println("Database MIgration - DONE")
	return db
}
