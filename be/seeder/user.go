package seeder

import (
	"errors"
	"log"
	"suplier/entities"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedUsers(db *gorm.DB) error {
	users := []struct {
		Username string
		Password string
		Role     string
	}{
		{"admin", "password", "USER"},
		{"staff", "password", "USER"},
	}

	for _, u := range users {
		var existing entities.User
		if err := db.Where("username = ?", u.Username).First(&existing).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {

				hashed, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
				if err != nil {
					return err
				}

				user := entities.User{
					Username:  u.Username,
					Password:  string(hashed),
					Role:      u.Role,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}

				if err := db.Create(&user).Error; err != nil {
					return err
				}

				log.Printf("✅ User %s created", u.Username)
			} else {
				return err
			}
		} else {
			log.Printf("ℹ️ User %s already exists, skipping", u.Username)
		}
	}

	return nil
}
