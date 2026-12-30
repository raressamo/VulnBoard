package accounts

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/raressamo/VulnBoard/internal/contracts"
)

const minNameLength = 2
const maxNameLength = 100
const maxEmailLength = 254
const minPasswordLength = 8
const requiredMessage = "Câmpul este obligatoriu."

var emailPattern = regexp.MustCompile(`^[a-z0-9.!#$%&'*+/=?^_{|}~-]+@[a-z0-9-]+(\.[a-z0-9-]+)+$`)

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateRegister(request registerRequest) map[string]string {
	return keepErrors(map[string]string{
		"name":     checkName(request.Name),
		"email":    checkEmail(request.Email),
		"password": checkPassword(request.Password),
	})
}

func validateLogin(request loginRequest) map[string]string {
	return keepErrors(map[string]string{
		"email":    checkRequired(request.Email),
		"password": checkRequired(request.Password),
	})
}

func keepErrors(messages map[string]string) map[string]string {
	fields := map[string]string{}
	for name, message := range messages {
		if message != "" {
			fields[name] = message
		}
	}
	return fields
}

func checkRequired(value string) string {
	if value == "" {
		return requiredMessage
	}
	return ""
}

func checkName(name string) string {
	length := utf8.RuneCountInString(name)
	if length < minNameLength || length > maxNameLength {
		return fmt.Sprintf("Numele trebuie să aibă între %d și %d de caractere.", minNameLength, maxNameLength)
	}
	if strings.ContainsFunc(name, isInvisible) {
		return "Numele conține caractere nepermise."
	}
	return ""
}

func isInvisible(r rune) bool {
	return unicode.In(r, unicode.Cc, unicode.Cf)
}

func checkEmail(email string) string {
	if len(email) > maxEmailLength || !emailPattern.MatchString(email) {
		return "Adresa de email nu este validă."
	}
	return ""
}

func checkPassword(password string) string {
	if utf8.RuneCountInString(password) < minPasswordLength {
		return fmt.Sprintf("Parola trebuie să aibă minimum %d caractere.", minPasswordLength)
	}
	if len(password) > maxPasswordBytes {
		return fmt.Sprintf("Parola poate avea maximum %d de octeți; diacriticele ocupă câte doi.", maxPasswordBytes)
	}
	if strings.ContainsRune(password, 0) {
		return "Parola conține caractere nepermise."
	}
	return ""
}

func checkRole(role string) string {
	if role != contracts.RoleMember && role != contracts.RoleAdmin {
		return "Rolul trebuie să fie member sau admin."
	}
	return ""
}
