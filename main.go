package main

import (
	"fmt"
	"os"

	"github.com/gosimple/slug"
	"github.com/spf13/viper"
)

const (
	DefaultBackupDir = "./tmp/"
	DefaultUserAgent = "Mozilla/5.0 (X11; Fedora; Linux x86_64; rv:94.0) Gecko/20100101 Firefox/94.0"
)

func main() {
	slug.Lowercase = false

	configFile := "ss-backup"

	if len(os.Args) > 1 {
		configFile = os.Args[1]
	}

	var config SmartSchoolClientConfig

	if err := readConfig(configFile, &config); err != nil {
		panic(err)
	}

	ss, err := NewSmartSchoolClient(config)
	if err != nil {
		panic(err)
	}

	if err = ss.Login(); err != nil {
		panic(err)
	}

	if err := ss.BackupMessages(); err != nil {
		panic(err)
	}

	if err := ss.BackupAlbums(); err != nil {
		panic(err)
	}
}

func readConfig(basename string, config *SmartSchoolClientConfig) error {
	fmt.Println("Reading config file:", basename)

	v := viper.New()

	v.SetConfigFile(basename) // name of config file
	v.AddConfigPath(".")      // optionally look for config in the working directory

	v.SetDefault("backupRoot", DefaultBackupDir)
	v.SetDefault("userAgent", DefaultUserAgent)
	v.SetDefault("albums", true)
	v.SetDefault("messages", true)
	v.SetDefault("stopEarly", true)
	v.SetDefault("debug", false)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return err
		}
	}

	config.URL = v.GetString("url")
	config.Username = v.GetString("username")
	config.Password = v.GetString("password")
	config.TOTPSecret = v.GetString("totpSecret")
	config.UserAgent = v.GetString("userAgent")
	config.BackupRoot = v.GetString("backupRoot")
	config.Albums = v.GetBool("albums")
	config.Messages = v.GetBool("messages")
	config.Debug = v.GetBool("debug")
	config.StopEarly = v.GetBool("stopEarly")

	return nil
}
