package main

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

func main() {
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

	for _, box := range AllBoxes() {
		if err := ss.SaveBox(box); err != nil {
			panic(err)
		}
	}
}

func readConfig(basename string, config *SmartSchoolClientConfig) error {
	fmt.Println("Reading config file:", basename)

	v := viper.New()

	v.SetConfigName(basename) // name of config file (without extension)
	v.AddConfigPath(".")      // optionally look for config in the working directory

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return err
		}
	}

	if v.IsSet("url") {
		config.URL = v.GetString("url")
	}

	if v.IsSet("username") {
		config.Username = v.GetString("username")
	}

	if v.IsSet("password") {
		config.Password = v.GetString("password")
	}

	if v.IsSet("totpSecret") {
		config.TOTPSecret = v.GetString("totpSecret")
	}

	if v.IsSet("userAgent") {
		config.UserAgent = v.GetString("userAgent")
	}

	if v.IsSet("backupRoot") {
		config.BackupRoot = v.GetString("backupRoot")
	}

	if v.IsSet("debug") {
		config.Debug = v.GetBool("debug")
	}

	if v.IsSet("stopEarly") {
		config.StopEarly = v.GetBool("stopEarly")
	} else {
		config.StopEarly = true
	}

	return nil
}
