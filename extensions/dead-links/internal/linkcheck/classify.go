package linkcheck

import (
	"context"
	"errors"
	"net"
	"net/http"
)

// Verdict is what an address answered.
type Verdict int

// The verdicts.
const (
	Unknown Verdict = iota // could not check: a 5xx, a timeout, another failure
	Alive
	Dead
)

// The reasons a dead address is dead, or why it could not be checked.
const (
	ReasonNotFound  = "404"
	ReasonGone      = "410"
	ReasonNoHost    = "dns"
	ReasonRefused   = "refused"
	ReasonTimeout   = "timeout"
	ReasonServer    = "server"
	ReasonRedirects = "redirects"
	ReasonAddress   = "address"
	ReasonLocal     = "local" // the owner's own computer or network, out of a container's reach
	ReasonOther     = "other"
)

// Result is one address's answer.
type Result struct {
	URL     string
	Verdict Verdict
	Status  int    // the last HTTP status, when there was one
	Reason  string // why dead, or why not checked; empty when alive
}

var errBadAddress = errors.New("not an address")

func fromStatus(address string, status int) Result {
	r := Result{URL: address, Status: status}
	switch {
	case status == http.StatusNotFound:
		r.Verdict, r.Reason = Dead, ReasonNotFound
	case status == http.StatusGone:
		r.Verdict, r.Reason = Dead, ReasonGone
	case status >= 200 && status < 400:
		r.Verdict = Alive
	case status >= 500:
		r.Reason = ReasonServer
	default:
		r.Reason = ReasonOther
	}
	return r
}

func fromError(address string, err error) Result {
	r := Result{URL: address, Verdict: Unknown, Reason: ReasonOther}
	var dns *net.DNSError
	var ne net.Error
	switch {
	case errors.As(err, &dns) && dns.IsNotFound:
		r.Verdict, r.Reason = Dead, ReasonNoHost
	case isRefused(err):
		r.Verdict, r.Reason = Dead, ReasonRefused
	case errors.Is(err, errTooManyRedirects):
		r.Reason = ReasonRedirects
	case errors.Is(err, errBadAddress):
		r.Reason = ReasonAddress
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		r.Reason = ReasonTimeout
	}
	return r
}
