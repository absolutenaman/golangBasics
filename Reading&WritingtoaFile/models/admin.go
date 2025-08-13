package models

type Admin struct {
	email    string
	password string
	user     User
}

func (Admin) New(email, password string, user User) Admin {
	return Admin{
		email:    email,
		password: password,
		user:     user,
	}
}
