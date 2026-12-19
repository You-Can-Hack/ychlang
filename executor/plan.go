package executor

import "github.com/You-Can-Hack/ychlang/parser"

type plan struct {
	metadata     *parser.Metadata
	services     map[string]Service
	serviceOrder []string
	downloads    []downloadTask
	configs      []serviceConfig
}

type downloadTask struct {
	request Request
	action  Action
}

type serviceConfig struct {
	service    string
	properties []parser.Property
	line       int
	column     int
}
