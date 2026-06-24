package data

import (
	"blipt/src/model"
	"os"

	"github.com/goccy/go-yaml"
	"github.com/sirupsen/logrus"
)

var World model.Manifest

func Init() error {

	y, err := os.ReadFile("manifest.yaml")
	if err != nil {
		logrus.Error("Initial manifest read error: " + err.Error())
		return err
	}

	err = yaml.Unmarshal(y, &World)
	if err != nil {
		logrus.Error("Manifest unmarshal error: " + err.Error())
		return err
	}

	return nil

}
