package mails

import (
	"fmt"
	"math/rand"
	"task-manager/lib/envlib"

	"gopkg.in/gomail.v2"
)

func SendAuthCodeEmail(toEmail string) (string, error) {
	m := gomail.NewMessage()
	code := fmt.Sprintf("%06d", rand.Intn(999_999))
	m.SetHeader("From", envlib.SmtpConfig.GetSenderEmail())
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Your Authentication Code")
	m.SetBody("text/plain", fmt.Sprintf("Your authentication code is: %s", code))
	return code, envlib.SmtpConfig.GetGoMailDealer().DialAndSend(m)
}
