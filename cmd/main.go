package main

import (
	"github.com/tmacro/shoreman/pkg/config"
	"io"
	"os"
	"path/filepath"

	"github.com/alecthomas/kong"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var CLI struct {
	Changes    ChangesCmd `cmd:"" help:"Print detected image changes"`
	Build      BuildCmd   `cmd:"" help:"Build images"`
	RepoPath   string     `help:"Path to shoreman repo" default:"."`
	ConfigPath string     `help:"Path to shoreman config" default:"shoreman.yaml"`
	GitRef     string     `help:"Git reference to inspect." default:"HEAD"`
	LogLevel   string     `help:"Set the log level." enum:"trace,debug,info,warn,error" default:"info"`
	LogFormat  string     `enum:"json,text" default:"text" help:"Set the log format. (json, text)"`
}

func main() {
	cmd := kong.Parse(&CLI,
		kong.Name("s3c-workbench"),
		kong.Description("Run a light S3C for development and testing."),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
		}),
	)

	var logLevel zerolog.Level
	switch CLI.LogLevel {
	case "trace":
		logLevel = zerolog.TraceLevel
	case "debug":
		logLevel = zerolog.DebugLevel
	case "info":
		logLevel = zerolog.InfoLevel
	case "warn":
		logLevel = zerolog.WarnLevel
	case "error":
		logLevel = zerolog.ErrorLevel
	default:
		panic("invalid log level: " + CLI.LogLevel)
	}

	var writer io.Writer
	switch CLI.LogFormat {
	case "json":
		writer = os.Stdout
	case "text":
		writer = zerolog.ConsoleWriter{Out: os.Stdout}
	default:
		panic("invalid log format: " + CLI.LogFormat)
	}

	log.Logger = zerolog.New(writer).Level(logLevel).With().Timestamp().Logger()

	var configPath string
	if filepath.IsAbs(CLI.ConfigPath) {
		configPath = CLI.ConfigPath
	} else {
		configPath = filepath.Join(CLI.RepoPath, CLI.ConfigPath)
	}

	cfg, err := config.LoadShoremanConfig(configPath)
	cmd.FatalIfErrorf(err)

	cfg.GitReference = CLI.GitRef
	if cfg.RepositoryPath == "" {
		cfg.RepositoryPath = CLI.RepoPath
	}

	err = cmd.Run(cfg)
	cmd.FatalIfErrorf(err)
}
