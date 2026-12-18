package logger

import (
	"os"
	"strings"
	"time"

	"github.com/arkharamadhan/go-mini-pos/config"
	"github.com/sirupsen/logrus"
)

func SetupLogger(cfg config.LogConfig, env string) {
	var formatter logrus.Formatter = &logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
	}

	if strings.ToLower(cfg.Format) != "json" && strings.ToLower(env) != "production" {
		formatter = &logrus.TextFormatter{
			ForceColors:     true,
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		}
	}

	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		level = logrus.InfoLevel
	}

	logrus.SetFormatter(formatter)
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(level)
	logrus.SetReportCaller(true)
}
