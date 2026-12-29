package harness

import (
	"github.com/spf13/viper"
)

type HarnessConfig struct {
	Key       string `mapstructure:"api_key"`
	Host      string `mapstructure:"host"`
	ModelName string `mapstructure:"model_name"`
	MaxLoop   uint   `mapstructure:"max_loop"`
}

func NewConfig(path string) (*HarnessConfig, error) {
	v := viper.New()
	v.SetConfigFile("config/" + path)

	config := &HarnessConfig{}
	if err := v.ReadInConfig(); err != nil {
		return config, err
	}
	if err := v.Unmarshal(config); err != nil {
		return config, err
	}
	return config, nil
}
