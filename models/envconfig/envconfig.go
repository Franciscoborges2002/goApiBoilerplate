package envconfig_models

type EnvConfig struct {
	Env string //possible, development
	/* API */
	HTTPPORT string //Http port address
	Version  string
	/* DATABASE */
	DBPath string //path to sqlite db
}
