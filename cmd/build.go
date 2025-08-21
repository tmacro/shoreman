package main

import "github.com/tmacro/shoreman/pkg/config"

type BuildCmd struct {}

func (c *BuildCmd) Run(cfg *config.Shoreman) error {
	return nil
}