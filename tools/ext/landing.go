package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

// The landing page is what a person sees at the static source's address:
// index.html and assets/ beside the signed v1/, which it only reads. It
// lists the extensions of the index publish wrote, so it names exactly what
// the app is offered. No product reads it, and it is not signed.

// repoURL is this repository on GitHub, which the page links to.
const repoURL = "https://github.com/smidjaworks/smidja-explorer-extensions"

// appURL is smidja explorer's own site, which the header and the footer link to.
const appURL = "https://smidjaworks.github.io/smidja-explorer/"

//go:embed landing
var landingFiles embed.FS

var landingPage = template.Must(template.ParseFS(landingFiles, "landing/index.html.tmpl"))

// landingItem is an extension as the page's card shows it.
type landingItem struct {
	Title, About, Publisher, Version, Icon, Page, Runtime string
}

// landingIndex is what the page reads of the source's index of extensions.
type landingIndex struct {
	Items []struct {
		Name      string
		Publisher struct{ Name string }
		Versions  []struct {
			Version, Key, IconURL string
			Title, About          map[string]string
			Attributes            struct{ Run struct{ Runtime string } }
		}
	}
}

// landingCommand writes the page anew into dist/site, as publish left it:
// a change of the page alone needs no signing.
func (r repo) landingCommand(args []string) error {
	if len(args) > 0 {
		return errors.New("landing takes nothing: it writes the page into dist/site")
	}
	return r.writeLanding(filepath.Join(r.root, "dist", "site"))
}

// writeLanding writes index.html and assets/ into site.
func (r repo) writeLanding(site string) error {
	raw, err := os.ReadFile(indexFile(site))
	if err != nil {
		return fmt.Errorf("the landing page needs the source, run publish first: %w", err)
	}
	var index landingIndex
	if err := json.Unmarshal(raw, &index); err != nil {
		return fmt.Errorf("the landing page: the index: %w", err)
	}
	var page bytes.Buffer
	if err := landingPage.Execute(&page, index.page()); err != nil {
		return err
	}
	logo, err := os.ReadFile(filepath.Join(r.root, "docs", "images", "logo.svg"))
	if err != nil {
		return err
	}
	files := map[string][]byte{"index.html": page.Bytes(), "assets/logo.svg": logo}
	for _, name := range []string{"landing.css", "Geist-Variable.woff2", "Geist-OFL.txt"} {
		if files["assets/"+name], err = landingFiles.ReadFile("landing/" + name); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Join(site, "assets"), 0o755); err != nil {
		return err
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(site, filepath.FromSlash(name)), body, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("== landing page: %d extensions, %s\n", len(index.Items), r.rel(filepath.Join(site, "index.html")))
	return nil
}

// landingData is what the page's template is given.
type landingData struct {
	Repo, App, Key string
	Items          []landingItem
}

// page is the index as the page shows it: each extension at its first
// listed version, the newest, in English.
func (x landingIndex) page() landingData {
	data := landingData{Repo: repoURL, App: appURL}
	for _, it := range x.Items {
		if len(it.Versions) == 0 {
			continue
		}
		v := it.Versions[0]
		id := it.Name[strings.LastIndex(it.Name, ".")+1:]
		data.Key = v.Key
		data.Items = append(data.Items, landingItem{
			Title: v.Title["en"], About: v.About["en"], Publisher: it.Publisher.Name, Version: v.Version,
			Icon: v.IconURL, Page: repoURL + "/tree/main/extensions/" + id, Runtime: v.Attributes.Run.Runtime,
		})
	}
	return data
}
