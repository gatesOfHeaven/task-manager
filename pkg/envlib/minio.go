package envlib

type minioConfigType struct {
	endpoint       string
	publicEndpoint string
	accessKey      string
	secretKey      string
	bucket         string
	useSSL         bool
}

func (c minioConfigType) Endpoint() string       { return c.endpoint }
func (c minioConfigType) PublicEndpoint() string { return c.publicEndpoint }
func (c minioConfigType) AccessKey() string      { return c.accessKey }
func (c minioConfigType) SecretKey() string      { return c.secretKey }
func (c minioConfigType) Bucket() string         { return c.bucket }
func (c minioConfigType) UseSSL() bool           { return c.useSSL }
