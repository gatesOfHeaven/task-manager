package envlib

import "fmt"

type smtpConfigType struct {
	host      string
	port      int
	username  string
	password  string
	fromEmail string
	fromName  string
}

func (c smtpConfigType) GetHost() string      { return c.host }
func (c smtpConfigType) GetPort() int         { return c.port }
func (c smtpConfigType) GetUsername() string  { return c.username }
func (c smtpConfigType) GetPassword() string  { return c.password }
func (c smtpConfigType) GetFromEmail() string { return c.fromEmail }
func (c smtpConfigType) GetFromName() string  { return c.fromName }
func (c smtpConfigType) GetAddr() string      { return fmt.Sprintf("%s:%d", c.host, c.port) }
