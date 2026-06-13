package bookProvider

import (
	"drolib/internal/models"

	"gorm.io/gorm"
)

type BookProvider struct {
	db *gorm.DB
}

func (ap *BookProvider) New(db *gorm.DB) *BookProvider {
	ap.db = db
	return ap
}

func (ap *BookProvider) Add() (uint64, error) {
	return 0, nil
}

func (ap *BookProvider) GetByID(id uint64) (*models.Book, error) {
	return nil, nil
}

func (ap *BookProvider) GetAll() ([]models.Book, error) {
	return nil, nil
}

func (ap *BookProvider) Remove() (uint64, error) {
	return 0, nil
}
