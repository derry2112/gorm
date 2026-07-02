package repository

import (
	"go.mod/internal/model"
	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUser(name *model.User) error
	GetAllUsers(page, limit int) ([]*model.User, error)
	GetUserByID(id uint) (*model.User, error)
	GetUserByEmail(email string) (*model.User, error)
	UpdateUser(user *model.User) error
	DeleteUser(id int) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateUser(name *model.User) error {
	return r.db.Create(name).Error
}

func (r *userRepository) GetUserByID(id uint) (*model.User, error) {
	var user model.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetAllUsers(page, limit int) ([]*model.User, error) {
	var users []*model.User
	offset := (page - 1) * limit
	err := r.db.Limit(limit).Offset(offset).Order("id asc").Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *userRepository) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	if err := r.db.Where("email=?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) UpdateUser(user *model.User) error {
	if err := r.db.Save(&model.User{}).Error; err != nil {
		return err
	}
	return nil
}

func (r *userRepository) DeleteUser(id int) error {
	return r.db.Delete(&model.User{}, id).Error
}
