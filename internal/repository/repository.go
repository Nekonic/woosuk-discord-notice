package repository

import (
	"woosuk-discord-notice/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// Repository handles database operations.
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new instance of Repository and connects to the SQLite database.
func NewRepository(dbPath string) (*Repository, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Auto Migrate the schema
	err = db.AutoMigrate(&model.Notice{})
	if err != nil {
		return nil, err
	}

	return &Repository{db: db}, nil
}

// SaveNotice saves a new notice to the database.
func (r *Repository) SaveNotice(notice *model.Notice) error {
	return r.db.Create(notice).Error
}

// ExistsByURL checks if a notice with the given URL already exists.
func (r *Repository) ExistsByURL(url string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Notice{}).Where("link = ?", url).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
