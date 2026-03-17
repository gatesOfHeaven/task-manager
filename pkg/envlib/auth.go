package envlib

import "fmt"

type authConfigType struct {
	host         string
	port         string
	clientID     string
	clientSecret string
	realm        string
	redirectURL  string
	https        bool
}

func (c authConfigType) GetBaseUrl() string {
	protocol := "http"
	if c.https {
		protocol = "https"
	}
	return fmt.Sprintf("%s://%s:%s/realms/%s", protocol, c.host, c.port, c.realm)
}

func (c authConfigType) GetRealmRelativePath() string {
	return fmt.Sprintf("/realms/%s", c.realm)
}

func (c authConfigType) GetClientID() string { return c.clientID }
func (c authConfigType) GetClientSecret() string { return c.clientSecret }
func (c authConfigType) GetRedirectURL() string { return c.redirectURL }