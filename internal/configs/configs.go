package configs

type AppParams struct {
	PortRun        string
	Debug          bool
	AllowedOrigins []string
	TrustedProxies []string
	ServiceAPIKey  string
	EnableSwagger  bool
}

type PostgresParams struct {
	Host        string
	Port        string
	User        string
	Password    string
	Database    string
	SSLMode     string
	AutoMigrate bool
}

type ADParams struct {
	Server         string
	Domain         string
	TimeoutSeconds int
}

type AuthParams struct {
	KeysDir               string
	ActiveKID             string
	Issuer                string
	Audience              string
	JWKSURL               string
	AccessTokenTtlMinutes int
	RefreshTokenTtlDays   int
}

type Configs struct {
	AppParams      AppParams
	PostgresParams PostgresParams
	ADParams       ADParams
	AuthParams     AuthParams
}
