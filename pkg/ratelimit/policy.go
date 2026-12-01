package ratelimit

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/farhapartex/utube/pkg/config"
)

// Policy is a named limit such as "login: 10 requests per minute". The name scopes the counters, so
// two policies never share a budget even for the same client.
type Policy struct {
	Name   string
	Rate   int
	Period time.Duration
	// Burst is how many requests may arrive at once; it defaults to Rate.
	Burst int
}

func (p Policy) String() string {
	return fmt.Sprintf("%s: %d/%s", p.Name, p.Rate, p.Period)
}

// ParsePolicy reads the "<requests>/<period>" format, for example "10/1m" or "5/1h".
func ParsePolicy(name, spec string) (Policy, error) {
	rateStr, periodStr, ok := strings.Cut(strings.TrimSpace(spec), "/")
	if !ok {
		return Policy{}, fmt.Errorf("ratelimit: policy %s: %q must look like 10/1m", name, spec)
	}

	rate, err := strconv.Atoi(rateStr)
	if err != nil || rate <= 0 {
		return Policy{}, fmt.Errorf("ratelimit: policy %s: rate in %q must be a positive integer", name, spec)
	}

	period, err := time.ParseDuration(periodStr)
	if err != nil || period <= 0 {
		return Policy{}, fmt.Errorf("ratelimit: policy %s: period in %q must be a positive duration", name, spec)
	}

	return Policy{Name: name, Rate: rate, Period: period, Burst: rate}, nil
}

// LoadPolicy reads a policy from env, falling back to defaultSpec. Invalid values are reported
// through the loader so startup fails instead of running without the intended limit.
func LoadPolicy(l *config.Loader, envKey, name, defaultSpec string) Policy {
	p, err := ParsePolicy(name, l.String(envKey, defaultSpec))
	l.Check(err)
	return p
}
