package services

import (
	"context"

	"github.com/You-Can-Hack/ychlang/executor"
)

type SSH struct {
	cfg serviceConfig
}

func NewSSH() *SSH {
	return &SSH{
		cfg: serviceConfig{port: 22},
	}
}

func (s *SSH) Name() string {
	return "ssh"
}

func (s *SSH) Configure(props map[string]any) error {
	return s.cfg.configure(s.Name(), props)
}

func (s *SSH) Validate() error {
	return s.cfg.validate(s.Name())
}

func (s *SSH) Actions() map[string]executor.Action {
	return map[string]executor.Action{
		"download": downloadAction,
	}
}

var _ executor.Service = (*SSH)(nil)

func downloadAction(ctx context.Context, req executor.Request) error {
	return downloadToFile(ctx, req)
}
