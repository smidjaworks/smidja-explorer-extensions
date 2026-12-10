package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// images builds each docker extension's image from the root, tagged as its
// manifest's run.image without the digest.
func (r repo) images(ids []string) error {
	exts, err := r.extensions(ids)
	if err != nil {
		return err
	}
	for _, e := range exts {
		if e.Manifest.Run.Runtime != "docker" {
			fmt.Printf("== image: %s runs as %q, no image\n", e.ID, e.Manifest.Run.Runtime)
			continue
		}
		tag := imageTag(e.Manifest.Run.Image)
		fmt.Printf("== image: %s as %s\n", e.ID, tag)
		dockerfile := filepath.Join("extensions", e.ID, "Dockerfile")
		if err := command(r.root, "docker", "build", "-f", dockerfile, "-t", tag, "."); err != nil {
			return fmt.Errorf("%s: %w", e.ID, err)
		}
	}
	return nil
}

// imageTag is an image reference without its digest.
func imageTag(image string) string {
	tag, _, _ := strings.Cut(image, "@")
	return tag
}
