// Before a service starts, Check looks over its Config and reports every
// problem it finds at once, so an operator fixes them in one go instead of
// one restart per mistake. The problems travel in a *Problems, which is an
// error. The service refuses to start whenever Check returns a non-nil
// error, and it now refuses on every config, including ones that are fine.
// An idea from an earlier chapter is wrong in this code.
//
// Done when: Check returns an error that is == nil for a valid Config, and
// for an invalid one returns an error whose text lists each problem,
// separated by "; ", in the order Addr, DataDir, Replicas.
package preflight

import "strings"

// Config is what the service reads at startup.
type Config struct {
	Addr     string
	DataDir  string
	Replicas int
}

// Problems collects the complaints from one check.
type Problems struct {
	list []string
}

func (p *Problems) Error() string {
	return strings.Join(p.list, "; ")
}

func (p *Problems) add(msg string) *Problems {
	if p == nil {
		p = &Problems{}
	}
	p.list = append(p.list, msg)
	return p
}

// Check reports what is wrong with cfg, or nil if nothing is.
func Check(cfg Config) error {
	var probs *Problems
	if cfg.Addr == "" {
		probs = probs.add("addr is empty")
	}
	if cfg.DataDir == "" {
		probs = probs.add("data dir is empty")
	}
	if cfg.Replicas < 1 {
		probs = probs.add("replicas must be at least 1")
	}
	if probs == nil {
		return nil
	}
	return probs
}
