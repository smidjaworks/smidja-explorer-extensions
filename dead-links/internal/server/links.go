package server

import (
	"net/url"
	"strings"

	"smidja.app/extensions/dead-links/internal/protocol"
)

// links are the addresses of a call's files, each once, in the order met,
// with the files that name each.
type links struct {
	addresses []string
	files     map[string][]protocol.GivenFile
}

// collect gathers the web addresses of the files' settled posts, the
// address each was saved from and their sidecars' posts. A held file gives
// none.
func collect(files []protocol.GivenFile) links {
	l := links{files: map[string][]protocol.GivenFile{}}
	for _, f := range files {
		if f.Held {
			continue
		}
		for _, a := range addressesOf(f) {
			l.add(a, f)
		}
	}
	return l
}

func addressesOf(f protocol.GivenFile) []string {
	var out []string
	if f.Sources != nil {
		for _, p := range f.Sources.Posts {
			out = append(out, p.URL)
		}
		out = append(out, f.Sources.Origin)
	}
	if f.Origin != nil {
		out = append(out, f.Origin.Referrer)
	}
	for _, s := range f.Sidecars {
		out = append(out, s.PostURL)
	}
	return out
}

func (l *links) add(address string, f protocol.GivenFile) {
	address = strings.TrimSpace(address)
	if !isWeb(address) {
		return
	}
	for _, seen := range l.files[address] {
		if seen.Ref == f.Ref {
			return
		}
	}
	if _, ok := l.files[address]; !ok {
		l.addresses = append(l.addresses, address)
	}
	l.files[address] = append(l.files[address], f)
}

func isWeb(address string) bool {
	u, err := url.Parse(address)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
