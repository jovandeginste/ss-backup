package smartschool

import (
	"fmt"

	"github.com/spf13/viper"
)

const (
	DefaultBackupDir = "./tmp/"
	DefaultUserAgent = "Mozilla/5.0 (X11; Fedora; Linux x86_64; rv:94.0) Gecko/20100101 Firefox/94.0"
)

func LoadConfig(basename string) (*SmartSchoolClientConfig, error) {
	fmt.Println("Reading config file:", basename)

	v := viper.New()

	v.SetConfigFile(basename)
	v.AddConfigPath(".")

	v.SetDefault("backupRoot", DefaultBackupDir)
	v.SetDefault("userAgent", DefaultUserAgent)
	v.SetDefault("albums", true)
	v.SetDefault("results", true)
	v.SetDefault("messages", true)
	v.SetDefault("stopEarly", true)
	v.SetDefault("debug", false)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var config SmartSchoolClientConfig
	if err := v.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
