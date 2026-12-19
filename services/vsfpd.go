package services

import "github.com/You-Can-Hack/ychlang/executor"

type VSFPD struct {
	cfg serviceConfig
}

func NewVSFPD() *VSFPD {
	return &VSFPD{
		cfg: serviceConfig{port: 21},
	}
}

func (s *VSFPD) Name() string {
	return "vsfpd"
}

func (s *VSFPD) Configure(props map[string]any) error {
	return s.cfg.configure(s.Name(), props)
}

func (s *VSFPD) Validate() error {
	return s.cfg.validate(s.Name())
}

func (s *VSFPD) Actions() map[string]executor.Action {
	return map[string]executor.Action{
		"download": downloadAction,
	}
}

var _ executor.Service = (*VSFPD)(nil)
