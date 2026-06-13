package authorsProvider

import (
	"database/sql"
	"drolib/internal/models"

	"gorm.io/gorm"
)

type AuthorProvider struct {
	db *gorm.DB
}

func (ap *AuthorProvider) New(db *gorm.DB) *AuthorProvider {
	ap.db = db
	return ap
}

func (ap *AuthorProvider) Add(firstName, lastName, link, country string) (*uint64, error) {
	author := models.Author{FirstName: firstName, LastName: lastName, Link: sql.NullString{Valid: link != "", String: link}, Country: sql.NullString{Valid: country != "", String: country}}
	result := ap.db.Create(&author)
	if result.Error != nil {
		return nil, result.Error
	}
	return &author.ID, nil
}

func (ap *AuthorProvider) GetByID(id uint64) (*models.Author, error) {
	var author models.Author
	result := ap.db.First(&author, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &author, nil
}

func (ap *AuthorProvider) GetAll() ([]models.Author, error) {
	var author []models.Author
	result := ap.db.Select("id", "firstName", "lastName").Find(&author)
	if result.Error != nil {
		return nil, result.Error
	}
	return author, nil
}

func (ap *AuthorProvider) Remove() {

}
