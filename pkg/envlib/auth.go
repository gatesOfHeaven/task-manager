package envlib

import "fmt"

type authConfigType struct {
	host         string
	port         string
	clientID     string
	clientSecret string
	realm        string
	redirectURL  string
}

func (c authConfigType) GetBaseUrl() string {
	if c.port == "443" {
		return fmt.Sprintf("https://%s/realms/%s", c.host, c.realm)
	}
	if c.port == "80" {
		return fmt.Sprintf("http://%s/realms/%s", c.host, c.realm)
	}
	return fmt.Sprintf("http://%s:%s/realms/%s", c.host, c.port, c.realm)
}

func (c authConfigType) GetRealmRelativePath() string {
	return fmt.Sprintf("/realms/%s", c.realm)
}

func (c authConfigType) GetClientID() string { return c.clientID }
func (c authConfigType) GetClientSecret() string { return c.clientSecret }
func (c authConfigType) GetRedirectURL() string { return c.redirectURL }