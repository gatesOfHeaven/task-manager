package envlib

import "fmt"

type dbConfigType struct {
	host     string
	port     string
	user     string
	password string
	name     string
}

func (c dbConfigType) GetConnectionString() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s", c.user, c.password, c.host, c.port, c.name)
}