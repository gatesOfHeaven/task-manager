package envlib

import "gopkg.in/gomail.v2"

type smtpConfigType struct {
	host     string
	port     int
	user     string
	password string
}

func (c smtpConfigType) GetSenderEmail() string {
	return c.user
}

func (c smtpConfigType) GetGoMailDealer() *gomail.Dialer {
	return gomail.NewDialer(c.host, c.port, c.user, c.password)
}