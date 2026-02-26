package config

type ErasmumuConfig struct {
	BaseURL string
}

func LoadErasmumuConfig() ErasmumuConfig {
	return ErasmumuConfig{
		BaseURL: EnvOr("ERASMUMU_URL", "http://localhost:8085"),
	}
}

type MI8Config struct {
	Address string
}

func LoadMI8Config() MI8Config {
	return MI8Config{
		Address: EnvOr("MI8_ADDRESS", "mi8:50051"),
	}
}
