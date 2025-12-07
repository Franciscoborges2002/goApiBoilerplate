package services

import (
	"context"
	"errors"
	"goApiBoilerplate/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserService struct {
	DB *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{DB: db}
}

func (srvc *UserService) GetById(ctx context.Context, id string) (*models.User, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}

	var user models.User
	//Check if it's an uuid
	if err := uuid.Validate(id); err == nil {
		return nil, errors.New("id is not valid")
	}

	// First try lookup by ID
	err := srvc.DB.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("no website found with provided id")
		} else {
			return nil, err // DB error on ID lookup
		}
	}

	return &user, nil
}

/* , filters models.ListWebsitesFilter */
func (srvc *UserService) GetList(ctx context.Context, pagination models.Pagination) (*[]models.User, *models.Pagination, error) {
	q := srvc.DB.WithContext(ctx).Model(&models.User{})

	if err := q.Count(pagination.Total).Error; err != nil {
		return nil, nil, err
	}

	var items []models.User
	if err := q.
		Order("updated_at DESC").
		Limit(pagination.PageSize).
		Offset((pagination.Page - 1) * pagination.PageSize).
		Find(&items).Error; err != nil {
		return nil, nil, err
	}

	return &items, &pagination, nil
}

/* func (srvc *UserService) Create(ctx context.Context, in dtos.UserCreationUpdateDto) (*[]models.User, error) {
	q := srvc.DB.WithContext(ctx).Model(&models.User{})

	return &items, nil
}

func (srvc *UserService) Update(ctx context.Context, in dtos.UserCreationUpdateDto) (*[]models.User, error) {
	q := srvc.DB.WithContext(ctx).Model(&models.User{})

	return &items, nil
}

func (srvc *UserService) Delete(ctx context.Context, in dtos.UserCreationUpdateDto) error {
	q := srvc.DB.WithContext(ctx).Model(&models.User{})

	return nil
}
*/
