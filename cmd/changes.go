package main

import (
	"github.com/use-go/spew"
	"github.com/tmacro/shoreman/pkg/config"
)

type ChangesCmd struct {}

func (c *ChangesCmd) Run(cfg *config.Shoreman) error {
	spew.Dump(cfg)
	return nil
}