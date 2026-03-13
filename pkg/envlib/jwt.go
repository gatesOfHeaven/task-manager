package envlib

import "time"

type jwtConfigType struct {
	secret            string
	accessExpiryMin   int
	refreshExpiryDays int
}

func (c jwtConfigType) GetSecret() []byte { return []byte(c.secret) }

func (c jwtConfigType) GetAccessExpiry() time.Duration {
	return time.Duration(c.accessExpiryMin) * time.Minute
}

func (c jwtConfigType) GetRefreshExpiry() time.Duration {
	return time.Duration(c.refreshExpiryDays) * 24 * time.Hour
}
