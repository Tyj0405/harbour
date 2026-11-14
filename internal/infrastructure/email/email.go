package email

import "fmt"

type Address struct {
	Name  string
	Email string
}

func (address Address) ToString() string {
	return fmt.Sprintf("\"%s\" <%s>", address.Name, address.Email)
}

type EmailClient interface {
	SendMail(recipient []Address, subject, mimetype, content string) error
}
