package main

import (
	"crypto/ed25519"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// publish checks, packs and signs every extension and writes them as a
// static marketplace source (the marketplace's marketplace static, its
// decision 0007) into dist/site/, then reads it back as smidja explorer does
// (mkt catalog -static) from a server on loopback. The checks it ran on each
// release (smidja extension check, and with -live the conformance check) go
// into the source's configuration, which lists them as the publisher's
// (the marketplace's decision 0015); README.md and CHANGELOG.md travel in
// the package, where the marketplace reads them.

// defaultBase is the path the source is served at on GitHub Pages,
// https://smidjaworks.github.io/smidja-explorer-extensions/. A path, not a
// whole URL: the documents' URLs are then host-relative, which a product
// resolves against the URL of the document they are in, and publish can
// check the very files it wrote, served at the same path on loopback.
const defaultBase = "/smidja-explorer-extensions"

// product is the product whose catalogue the source holds.
const product = "explorer"

// pagesFileCap is the largest file GitHub Pages serves: 100 MB.
const pagesFileCap = 100_000_000

// runner runs a program in a folder, its output shown; the tests fake it.
type runner func(dir, name string, args ...string) error

// tool is a program publish runs: its folder ("" for the root) and its
// command line's first words.
type tool struct {
	dir  string
	argv []string
}

// publishing is one publish: the repository, the tools and how they run,
// the signing key's file and the source's path.
type publishing struct {
	r      repo
	run    runner
	smidja tool
	mkt    tool
	market tool // the marketplace's server binary, for marketplace static
	key    string
	base   string
	live   bool                                   // run the conformance check on each Go extension
	liveFn func(smidja string, e extension) error // the conformance check; the tests fake it
}

func (r repo) publishCommand(args []string) error {
	p := publishing{r: r, run: command, liveFn: r.checkLive}
	ids, err := flags("publish", args, func(fs *flag.FlagSet) {
		fs.StringVar(&p.key, "key", os.Getenv("SMIDJA_SIGNING_KEY"), "the signing key file, outside the repository")
		fs.StringVar(&p.base, "base", defaultBase, "the path the source is served at on its host")
		fs.BoolVar(&p.live, "live", false, "also build and start each Go extension and run the conformance check against it")
	})
	if err != nil {
		return err
	}
	if len(ids) > 0 {
		return errors.New("publish takes no ids: the source lists every extension")
	}
	smidja, err := r.smidjaPath()
	if err != nil {
		return err
	}
	if p.mkt, err = r.marketplaceTool("MKT", "mkt", "smidja-marketplace-cli"); err != nil {
		return err
	}
	if p.market, err = r.marketplaceTool("MARKETPLACE", "marketplace", "smidja-marketplace"); err != nil {
		return err
	}
	p.smidja = tool{argv: []string{smidja}}
	return p.publish()
}

// marketplaceTool finds one of the marketplace's programs: mkt (the
// publisher's tool, in its module smidja-marketplace-cli) or marketplace
// (the server, whose marketplace static writes a source). $<env>, else name
// on PATH, else go run in the marketplace's repository beside this one,
// whose go.work joins its modules.
func (r repo) marketplaceTool(env, name, module string) (tool, error) {
	if p := os.Getenv(env); p != "" {
		return tool{argv: []string{p}}, nil
	}
	if p, err := exec.LookPath(name); err == nil {
		return tool{argv: []string{p}}, nil
	}
	dir := filepath.Join(filepath.Dir(r.root), "smidja-marketplace")
	pkg := "./" + module + "/cmd/" + name
	if _, err := os.Stat(filepath.Join(dir, module, "cmd", name)); err == nil {
		return tool{dir: dir, argv: []string{"go", "run", pkg}}, nil
	}
	return tool{}, fmt.Errorf("%s not found: set %s, put %s on PATH, or have smidja-marketplace beside this repository", name, env, name)
}

// call runs the tool with args.
func (t tool) call(run runner, root string, args ...string) error {
	dir := t.dir
	if dir == "" {
		dir = root
	}
	return run(dir, t.argv[0], append(slices.Clone(t.argv[1:]), args...)...)
}

// publish runs the steps: the keys, the packages, the source, its checks.
func (p publishing) publish() error {
	if !strings.HasPrefix(p.base, "/") {
		return fmt.Errorf("-base %q: a path on the host, starting with /", p.base)
	}
	p.base = strings.TrimSuffix(p.base, "/")
	pubs, priv, err := p.keys()
	if err != nil {
		return err
	}
	dist := filepath.Join(p.r.root, "dist")
	packages, site := filepath.Join(dist, "packages"), filepath.Join(dist, "site")
	ran, err := p.packAll(packages)
	if err != nil {
		return err
	}
	if err := p.writeSite(packages, site, pubs, priv, ran); err != nil {
		// A source that failed a check is not left for pages to commit.
		return errors.Join(err, removeInDist(p.r.root, site))
	}
	fmt.Printf("== published into %s, served at %s/\n", p.r.rel(site), p.base)
	return nil
}

// writeSite writes the source and its landing page into site and checks
// them.
func (p publishing) writeSite(packages, site string, pubs []string, priv ed25519.PrivateKey, ran []releaseChecks) error {
	if err := p.build(packages, site, pubs, priv, ran); err != nil {
		return err
	}
	if err := checkListed(site, ran); err != nil {
		return err
	}
	if err := p.r.writeLanding(site); err != nil {
		return err
	}
	if err := checkSizes(site, pagesFileCap); err != nil {
		return err
	}
	if err := p.verify(site, encodePublic(priv)); err != nil {
		return fmt.Errorf("the source does not read back: %w", err)
	}
	return nil
}

// keys are market/publisher.pub's public keys and the signing key, whose
// public part must be one of them.
func (p publishing) keys() ([]string, ed25519.PrivateKey, error) {
	if p.key == "" {
		return nil, nil, errors.New("no signing key: give -key <file> or SMIDJA_SIGNING_KEY (README, Publishing); a source is never published unsigned")
	}
	pubs, err := readPublicKeys(filepath.Join(p.r.root, "market", "publisher.pub"))
	if err != nil {
		return nil, nil, err
	}
	priv, err := readSigningKey(p.key)
	if err != nil {
		return nil, nil, err
	}
	if !slices.Contains(pubs, encodePublic(priv)) {
		return nil, nil, fmt.Errorf("the key %s is not one of market/publisher.pub's: put its public part there, or give the publisher's key", p.key)
	}
	return pubs, priv, nil
}

// packAll checks, packs and signs every extension ready to publish into a
// fresh dir; one whose image is not pushed yet is left out. It gives the
// checks each release passed.
func (p publishing) packAll(dir string) ([]releaseChecks, error) {
	exts, err := p.r.extensions(nil)
	if err != nil {
		return nil, err
	}
	if err := freshDir(p.r.root, dir); err != nil {
		return nil, err
	}
	var ran []releaseChecks
	for _, e := range exts {
		if !e.ready() {
			fmt.Printf("== publish: %s left out: its run.image has the placeholder digest until the image is pushed\n", e.ID)
			continue
		}
		checks, err := p.checkOne(e)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.ID, err)
		}
		fmt.Printf("== pack: %s\n", e.ID)
		if err := p.smidja.call(p.run, p.r.root, packArgs(e, dir, p.key)...); err != nil {
			return nil, fmt.Errorf("%s: %w", e.ID, err)
		}
		ran = append(ran, checks)
	}
	if len(ran) == 0 {
		return nil, errors.New("nothing to publish: no extension is ready")
	}
	return ran, nil
}

// checkOne runs smidja explorer's check of the folder (smidja extension check)
// and, with -live, the conformance check against the running tool; a
// failure stops the publish. It gives what ran.
func (p publishing) checkOne(e extension) (releaseChecks, error) {
	c := releaseChecks{Kind: "extension", Name: e.Manifest.Publisher.ID + "." + e.ID, Version: e.Manifest.Version}
	fmt.Printf("== check: %s\n", e.ID)
	if err := p.smidja.call(p.run, p.r.root, "extension", "check", e.Dir); err != nil {
		return c, err
	}
	c.Ran = append(c.Ran, checkProduct)
	switch {
	case p.live && e.isGo():
		fmt.Printf("== conformance: %s\n", e.ID)
		if err := p.liveFn(p.smidja.argv[0], e); err != nil {
			return c, err
		}
		c.Ran = append(c.Ran, checkConformance)
	case p.live:
		fmt.Printf("%s is not a Go module: no conformance check here; run it by hand (check -address)\n", e.ID)
	}
	return c, nil
}

// placeholderDigest is the digest run.image holds until its image is pushed.
var placeholderDigest = "@sha256:" + strings.Repeat("0", 64)

// ready says whether the extension can be published: its image, if it has
// one, is pinned to a real digest.
func (e extension) ready() bool {
	return !strings.HasSuffix(e.Manifest.Run.Image, placeholderDigest)
}

// build writes the source into site with marketplace static, from
// market/static.json with the publisher's keys and the checks that ran
// filled in and the signing key as mkt reads one, both in a temporary
// folder removed after.
func (p publishing) build(packages, site string, pubs []string, priv ed25519.PrivateKey, ran []releaseChecks) error {
	tmp, err := os.MkdirTemp("", "ext-publish-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	config := filepath.Join(tmp, "static.json")
	if err := writeStaticConfig(filepath.Join(p.r.root, "market", "static.json"), config, pubs, ran); err != nil {
		return err
	}
	key, err := writeSourceKey(tmp, priv)
	if err != nil {
		return err
	}
	if err := removeInDist(p.r.root, site); err != nil {
		return err
	}
	fmt.Println("== static source")
	return p.market.call(p.run, p.r.root, "static", "-config", config, "-packages", packages,
		"-key", key, "-out", site, "-base", p.base)
}

// freshDir makes dir empty, a folder of dist/.
func freshDir(root, dir string) error {
	if err := removeInDist(root, dir); err != nil {
		return err
	}
	return os.MkdirAll(dir, 0o755)
}

// removeInDist removes dir, which must be inside the root's dist/: the
// build's output, never anything else.
func removeInDist(root, dir string) error {
	rel, err := filepath.Rel(filepath.Join(root, "dist"), dir)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return fmt.Errorf("%s is not a folder of dist/", dir)
	}
	return os.RemoveAll(dir)
}
