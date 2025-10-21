package main

import (
	"evaluator/internal/application"

	"github.com/sirupsen/logrus"
)

func init() {
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetOutput(logrus.StandardLogger().Out)
	logrus.SetLevel(logrus.DebugLevel)
}

func main() {
	app, err := application.New()
	if err != nil {
		logrus.Fatal(err)
	}

	err = app.Run()
	if err != nil {
		logrus.Fatal(err)
	}
}
