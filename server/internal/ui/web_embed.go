package ui

import (
	"embed"
	"io/fs"
	"log"
)

// WebDistFS contains embedded frontend build artifacts under dist/.
//
//go:embed dist/**
var WebDistFS embed.FS

// StaticFS exposes the dist root as a regular fs.FS for HTTP file serving.
var StaticFS fs.FS

func init() {
	sub, err := fs.Sub(WebDistFS, "dist")
	if err != nil {
		log.Fatalf("failed to init embedded web dist: %v", err)
	}
	StaticFS = sub
}
