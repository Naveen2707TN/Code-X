package service

import (
	modal "backend/Modal"
	"regexp"
)

func Login_Service(user modal.User_Login) string {
	if !valid_Email(user.Email) {
		return "email id format is not valid !"
	}else {
		
	}
}

func valid_Email(email string) bool{
	var emailRegex = regexp.MustCompile(
    `^[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+` +
    `@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?` +
    `(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)

	return len(email) < 254 && emailRegex.MatchString(email)
}