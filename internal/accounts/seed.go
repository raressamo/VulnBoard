package accounts

import (
	"github.com/raressamo/VulnBoard/internal/contracts"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const demoPassword = "parola-demo-2026"

func Seed(db *gorm.DB) error {
	hash, err := hashPassword(demoPassword)
	if err != nil {
		return err
	}
	users := demoUsers()
	for i := range users {
		users[i].PasswordHash = hash
	}
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&users).Error
}

func demoUsers() []User {
	return []User{
		{Name: "Ioana Marin", Email: "ioana@vulnboard.test", Role: contracts.RoleMember, Bio: "Dezvoltă aplicații de rezervări și publică versiuni de test."},
		{Name: "Andrei Popescu", Email: "andrei@vulnboard.test", Role: contracts.RoleMember, Bio: "Testează aplicații web și urmărește problemele de control al accesului."},
		{Name: "Elena Dumitru", Email: "elena@vulnboard.test", Role: contracts.RoleMember, Bio: "Studentă la informatică, interesată de securitatea API-urilor."},
		{Name: "Mihai Stan", Email: "admin@vulnboard.test", Role: contracts.RoleAdmin, Bio: "Administrează platforma VulnBoard."},
	}
}
