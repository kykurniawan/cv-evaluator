package application

import "github.com/sirupsen/logrus"

type Application struct{}

func New() (*Application, error) {
	return &Application{}, nil
}

func (app *Application) Run() error {
	logrus.Debug("runnig application...")
	return nil
}
