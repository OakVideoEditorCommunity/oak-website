package main

import (
	"encoding/json"
	"html"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var heading = regexp.MustCompile("(?is)<h1[^>]*>(.*?)</h1>")
var tags = regexp.MustCompile("<[^>]+>")
var article = regexp.MustCompile("(?is)<(?:article|main)[^>]*>(.*?)</(?:article|main)>")

func docs(w http.ResponseWriter, r *http.Request) {
	root := env("DOCS__HTML_DIR", "/data/docs-html")
	var index struct {
		Versions []string `json:"versions"`
		Latest   string   `json:"latest"`
	}
	raw, err := os.ReadFile(filepath.Join(root, "versions.json"))
	versioned := err == nil && json.Unmarshal(raw, &index) == nil && len(index.Versions) > 0
	if !versioned {
		index.Versions = []string{"latest"}
	}
	if index.Latest == "" {
		index.Latest = index.Versions[0]
	}
	if r.URL.Path == "/api/v1/docs/versions" {
		respond(w, index)
		return
	}
	version := r.PathValue("version")
	if version == "" {
		version = r.URL.Query().Get("version")
	}
	if version == "" {
		version = index.Latest
	}
	found := false
	for _, v := range index.Versions {
		if version == v {
			found = true
		}
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	if versioned {
		root = filepath.Join(root, version)
	}
	result := object{"version": version}
	var page object
	for _, lang := range []string{"zh", "en"} {
		toc := []object{}
		dir := filepath.Join(root, lang)
		filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if strings.HasPrefix(d.Name(), "_") {
					return fs.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".html") || !d.Type().IsRegular() {
				return nil
			}
			rel, _ := filepath.Rel(dir, path)
			slug := strings.TrimSuffix(filepath.ToSlash(rel), ".html")
			if slug == "search" || slug == "genindex" {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			body := string(raw)
			title := slug
			if match := heading.FindStringSubmatch(body); match != nil {
				title = strings.TrimSpace(strings.TrimSuffix(html.UnescapeString(tags.ReplaceAllString(match[1], "")), "¶"))
			}
			toc = append(toc, object{"slug": slug, "title": title, "lang": lang})
			if lang == r.PathValue("lang") && slug == r.PathValue("slug") {
				if match := article.FindStringSubmatch(body); match != nil {
					body = match[1]
				}
				page = object{"slug": slug, "title": title, "lang": lang, "version": version, "html": body}
			}
			return nil
		})
		result[lang] = toc
	}
	if r.PathValue("slug") != "" {
		if page == nil {
			http.NotFound(w, r)
			return
		}
		respond(w, page)
		return
	}
	respond(w, result)
}
