// Package web embeds the management dashboard static assets.
package web

import "embed"

// Assets contains all embedded web dashboard files.
//
//go:embed index.html setup.html login.html assets/*
var Assets embed.FS
