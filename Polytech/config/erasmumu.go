package config

type ErasmumuConfig struct {
	BaseURL string
}

func LoadErasmumuConfig() ErasmumuConfig {
	return ErasmumuConfig{
		BaseURL: EnvOr("ERASMUMU_URL", "http://localhost:8085"),
	}
}
