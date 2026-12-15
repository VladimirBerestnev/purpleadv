package product

import (
	"errors"
	"order-api/pkg/db"
	"order-api/pkg/models"

	"gorm.io/gorm/clause"
)

type Repo struct {
	db *db.Db
}

func NewRepo(db *db.Db) *Repo {
	return &Repo{
		db: db,
	}
}

func (repo *Repo) Create(product *models.Product) (*models.Product, error) {
	result := repo.db.DB.Create(product)
	if result.Error != nil {
		return nil, result.Error
	}
	return product, nil
}

func (repo *Repo) GetById(id uint64) (*models.Product, error) {
	var product models.Product
	result := repo.db.DB.First(&product, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &product, nil
}

func (repo *Repo) Update(product *models.Product) (*models.Product, error) {
	result := repo.db.DB.Clauses(clause.Returning{}).Updates(product)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, errors.New("product not found")
	}
	return product, nil
}

func (repo *Repo) Delete(id uint64) error {
	result := repo.db.DB.Delete(&models.Product{}, id)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
