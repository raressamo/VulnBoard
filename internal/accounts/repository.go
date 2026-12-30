package accounts

import (
	"context"
	"errors"
	"fmt"

	"github.com/raressamo/VulnBoard/internal/contracts"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type repository struct {
	db *gorm.DB
}

func (r *repository) create(ctx context.Context, user *User) error {
	err := r.db.WithContext(ctx).Create(user).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return errEmailTaken
	}
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (r *repository) findByEmail(ctx context.Context, email string) (User, error) {
	return findUser(r.db.WithContext(ctx).Where("email = ?", email))
}

func (r *repository) findByID(ctx context.Context, id int64) (User, error) {
	return findUser(r.db.WithContext(ctx).Where("id = ?", id))
}

func (r *repository) updateRole(ctx context.Context, id int64, role string) (User, error) {
	var user User
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		admins, err := lockAdmins(tx)
		if err != nil {
			return err
		}
		if user, err = findUser(tx.Where("id = ?", id)); err != nil {
			return err
		}
		if role != contracts.RoleAdmin && len(admins) == 1 && admins[0] == id {
			return errLastAdmin
		}
		user.Role = role
		if err := tx.Model(&user).Update("role", role).Error; err != nil {
			return fmt.Errorf("update role: %w", err)
		}
		return nil
	})
	return user, err
}

func lockAdmins(tx *gorm.DB) ([]int64, error) {
	var ids []int64
	query := tx.Model(&User{}).Where("role = ?", contracts.RoleAdmin).Order("id")
	if err := query.Clauses(clause.Locking{Strength: "UPDATE"}).Pluck("id", &ids).Error; err != nil {
		return nil, fmt.Errorf("lock admins: %w", err)
	}
	return ids, nil
}

func findUser(query *gorm.DB) (User, error) {
	var user User
	err := query.Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return User{}, contracts.ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find user: %w", err)
	}
	return user, nil
}
