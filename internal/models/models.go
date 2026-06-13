package models

import (
	"database/sql"
	"time"
)

type User struct {
	ID        uint64    `gorm:"primarykey" json:"id,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Name      string    `gorm:"not null;unique" json:"name"`
	IsAdmin   bool      `gorm:"default:false" json:"is_admin"`
	Password  string    `gorm:"not null;->:false;<-:create"`
}

type Author struct {
	ID        uint64         `gorm:"primarykey" json:"id,omitempty"`
	CreatedAt time.Time      `json:"createdAt,omitzero"`
	UpdatedAt time.Time      `json:"updatedAt,omitzero"`
	LastName  string         `json:"lastName"`
	FirstName string         `json:"firstName"`
	Link      sql.NullString `json:"link,omitzero"`
	Country   sql.NullString `json:"country,omitzero"`
	// Image?
	Books []*Book `gorm:"many2many:books_authors" json:"books,omitempty"`
}

type Publisher struct {
	ID          uint64    `gorm:"primarykey" json:"id,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Name        string    `json:"name"`
	Country     string    `json:"country"`
	City        string    `json:"city"`
	Established uint16    `json:"established"`
	IsActive    bool      `json:"isActive"`
	Books       []Book    `gorm:"polymorphic:Publisher;"`
}

type Book struct {
	ID          uint64      `gorm:"primarykey" json:"id,omitempty"`
	CreatedAt   time.Time   `json:"createdAt"`
	UpdatedAt   time.Time   `json:"updatedAt"`
	AddedAt     time.Time   `json:"addedAt"`
	Authors     []*Author   `gorm:"many2many:books_authors" json:"authors"`
	Categories  []*Category `gorm:"many2many:books_categories" json:"categories"`
	Name        string      `gorm:"not null" json:"name"`
	PublishedAt uint16      `json:"publishedAt"`
	Link        string      `json:"link"`
	//Q? image or images? And store it in DB or locally/S3
	PageCount     uint16 `json:"pageCount"`
	PublisherID   uint   `gorm:"not null" json:"publisherId"`
	PublisherType string `gorm:"not null" json:"publisherType"`
	Publisher     string `gorm:"not null" json:"publisher"`
	Description   string `json:"description"`
	Price         uint16 `gorm:"default:0" json:"price"`
	//Q? Think about Owner. because it might be gift, would be cool to track this information as well
	Language  string `json:"language"`
	Condition uint8  `gorm:"check:condition > -1 AND condition <11" json:"condition"`
}

type Category struct {
	ID          uint64    `gorm:"primarykey" json:"id,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `gorm:"not null" json:"description"`
	Books       []*Book   `gorm:"many2many:books_categories;"`
}
