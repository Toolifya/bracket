package main

import "log/slog"

// Config demonstrates typed, environment-backed configuration. Every field is
// loaded by generated code; defaults keep the example runnable out of the box.
//
//bracket:config
type Config struct {
	Addr string `env:"BRACKET_ADDR" default:":8080"`
	Env  string `env:"BRACKET_ENV" default:"development"`
}

// Greeter is provided once and shared by the container.
type Greeter struct {
	Message string
	Logger  *slog.Logger
}

// NewGreeter receives its dependencies as ordinary function parameters.
//
//bracket:provide
func NewGreeter(config *Config, logger *slog.Logger) *Greeter {
	return &Greeter{
		Message: "bracket " + config.Env,
		Logger:  logger,
	}
}

// App demonstrates constructor-free injection: fields are filled directly by
// the generated container, without reflection or a service locator.
//
//bracket:inject
type App struct {
	Config  *Config
	Greeter *Greeter
	Logger  *slog.Logger
}
