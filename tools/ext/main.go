// Command ext is the repository's one entry point for all its extensions,
// run from the root (go run ./tools/ext, or the Taskfile's tasks): list
// them, test, vet, lint and format every Go module, build each Docker image, run
// smidja explorer's conformance check (smidja extension check) against each,
// pack and sign each (smidja extension pack), publish them all as a static
// marketplace source (marketplace static) and commit that to the gh-pages branch,
// and make a new one from the template.
//
// main.go is the commands; repo.go the repository's extensions and
// modules; gotools.go go test, go vet and golangci-lint; smidja.go the check
// and the package; live.go a Go extension started here for the check;
// image.go docker build; publish.go the static source's steps, market.go
// market/'s files and the keys, verify.go the source read back and its
// files' sizes, landing.go the page a person sees at its address (landing/),
// pages.go the gh-pages branch; newext.go a new extension
// from the template.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

const usage = `ext <command> [flags] [id...]

  list                       the extensions: id, version, runtime, name
  test [id...]               go test ./... in every Go module (or those of the ids)
  vet [id...]                gofmt -l and go vet ./...
  lint [id...]               golangci-lint run ./... (.golangci.yml at the root)
  fmt [id...]                golangci-lint fmt ./... (gofmt, goimports)
  image [id...]              docker build of each extension whose runtime is docker
  check [-live] [-address A -key K] [id...]
                             smidja extension check on each folder; -live also builds
                             a Go extension, starts it on loopback with a fresh key
                             and runs the conformance check against it; -address
                             checks one tool run by hand
  pack [-key FILE] [id...]   smidja extension pack into dist/, signed with FILE or
                             SMIDJA_SIGNING_KEY (a key file outside the repository)
  publish [-key FILE] [-base PATH]
                             every extension packed and signed into dist/packages,
                             then the static marketplace source into dist/site
                             (marketplace static, market/static.json, market/publisher.pub),
                             read back from loopback with mkt catalog -static;
                             PATH is where it is served, default /smidja-explorer-extensions
  landing                    the source's landing page written anew into dist/site,
                             as publish does; needs no key
  pages                      dist/site committed as the local branch gh-pages (never pushed)
  new <id>                   extensions/<id> from templates/go-docker

smidja is $SMIDJA, else smidja on PATH, else ../smidja-explorer/bin/smidja beside this repository.
mkt is $MKT, else mkt on PATH, else go run ./smidja-marketplace-cli/cmd/mkt in
../smidja-marketplace; marketplace likewise ($MARKETPLACE, PATH, or
./smidja-marketplace/cmd/marketplace there).`

// errFailed is a command that ran and found something wrong, said already.
var errFailed = errors.New("failed")

func main() {
	if err := run(os.Args[1:]); err != nil {
		if !errors.Is(err, errFailed) {
			fmt.Fprintln(os.Stderr, "ext:", err)
		}
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Println(usage)
		return errFailed
	}
	r, err := findRepo()
	if err != nil {
		return err
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "list":
		return r.list()
	case "test", "vet", "lint", "fmt":
		return r.goTool(cmd, rest)
	case "image":
		return r.images(rest)
	case "check":
		return r.checkCommand(rest)
	case "pack":
		return r.packCommand(rest)
	case "publish":
		return r.publishCommand(rest)
	case "landing":
		return r.landingCommand(rest)
	case "pages":
		return r.pagesCommand(rest)
	case "new":
		return r.newCommand(rest)
	}
	return fmt.Errorf("unknown command %q\n\n%s", cmd, usage)
}

// flags parses a command's flags, which come before its ids.
func flags(name string, args []string, define func(*flag.FlagSet)) ([]string, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	define(fs)
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	return fs.Args(), nil
}
