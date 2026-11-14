package email

import (
	"fmt"

	gomail "gopkg.in/mail.v2"
)

type SmtpClient struct {
	host     string
	port     uint16
	username string
	password string
	headers  map[string]string

	Sender Address
}

func NewClient(host string, port uint16, username, password string, sender Address, headers map[string]string) *SmtpClient {
	return &SmtpClient{host, port, username, password, headers, sender}
}

func (client *SmtpClient) SendMail(recipients []Address, subject, mimetype, content string) error {
	sender := client.Sender

	var recipientStrings []string
	for _, recipient := range recipients {
		recipientStrings = append(recipientStrings, recipient.ToString())
	}

	message := gomail.NewMessage()
	message.SetHeader("From", fmt.Sprintf("\"%s\" <%s>", sender.Name, sender.Email))
	message.SetHeader("To", recipientStrings...)
	message.SetHeader("Subject", subject)
	for key, val := range client.headers {
		message.SetHeader(key, val)
	}

	message.SetBody(mimetype, content)

	dialer := gomail.NewDialer(client.host, int(client.port), client.username, client.password)

	return dialer.DialAndSend(message)
}
