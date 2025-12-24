package repositories

import (
	"suplier/entities"

	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

type UserRepository interface {
	Authentication(username string) (*entities.User, error)
	Register(user *entities.User) error
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Authentication(username string) (*entities.User, error) {
	var user entities.User
	err := r.db.
		Where("username = ?", username).
		First(&user).
		Error

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Register(user *entities.User) error {
	return r.db.Create(user).Error
}
