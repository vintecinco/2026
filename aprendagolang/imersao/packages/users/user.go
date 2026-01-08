package users

type User struct {
	Name string
	Age  uint8
}

func New(name string, age uint8) User {
	return User{
		Name: name,
		Age:  age,
	}
}

func addYear(u User) {
	u.Age++
}
