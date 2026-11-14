package env

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type FilestoreType string

var LocalFilestoreType FilestoreType = "local"

type FilestoreConfig struct {
	Type     FilestoreType `envconfig:"TYPE"`
	Filepath string        `envconfig:"FILEPATH"`
}

func LoadFilestoreConfig() FilestoreConfig {
	var conf FilestoreConfig
	if err := envconfig.Process("FILESTORE", &conf); err != nil {
		panic(fmt.Sprintf("Failed to load filestore config: %v", err))
	}
	return conf
}
