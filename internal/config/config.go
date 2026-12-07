package config

import (
	"fmt"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	Develop   bool   `koanf:"develop"`
	InMemory  bool   `koanf:"in-memory"`
	DummyData bool   `koanf:"dummyData"`
	API       API    `koanf:"api"`
	DBPath    string `koanf:"dbpath"`
	JWTPath   string `koanf:"jwtpath"`
}

type API struct {
	Host string `koanf:"host"`
	Port int    `koanf:"port"`
}

func LoadConf(path string) (*Config, error) {
	k := koanf.New(".")

	err := k.Load(file.Provider(path), yaml.Parser())
	if err != nil {
		fmt.Printf("Loading config file failed. Err: %s", err.Error())
		return nil, err
	}
	var config Config

	err = k.Unmarshal("", &config)
	if err != nil {
		fmt.Printf("Unmarshalling failed. Err: %s", err.Error())
		return nil, err
	}
	return &config, nil
}
