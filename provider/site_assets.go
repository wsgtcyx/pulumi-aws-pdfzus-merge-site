package provider

import (
	"embed"
	"fmt"
	"io/fs"
	"mime"
	"path"
	"sort"
	"strings"
)

//go:embed site/dist
var embeddedSite embed.FS

type siteObject struct {
	Key          string
	Content      string
	ContentType  string
	CacheControl string
}

func loadSiteObjects() ([]siteObject, error) {
	objects := make([]siteObject, 0, 8)

	err := fs.WalkDir(embeddedSite, "site/dist", func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}

		contents, err := embeddedSite.ReadFile(current)
		if err != nil {
			return fmt.Errorf("read embedded asset %s: %w", current, err)
		}

		key := strings.TrimPrefix(current, "site/dist/")
		objects = append(objects, siteObject{
			Key:          key,
			Content:      string(contents),
			ContentType:  detectContentType(key),
			CacheControl: cacheControlForKey(key),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(objects, func(i, j int) bool {
		return objects[i].Key < objects[j].Key
	})

	return objects, nil
}

func detectContentType(key string) string {
	switch ext := strings.ToLower(path.Ext(key)); ext {
	case ".html":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "application/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	default:
		if mimeType := mime.TypeByExtension(ext); mimeType != "" {
			return mimeType
		}
		return "application/octet-stream"
	}
}

func cacheControlForKey(key string) string {
	if strings.HasSuffix(key, ".html") {
		return "no-cache, no-store, must-revalidate"
	}
	if strings.Contains(key, "/assets/") {
		return "public, max-age=31536000, immutable"
	}
	return "public, max-age=3600"
}

func hasSiteObject(objects []siteObject, expected string) bool {
	for _, object := range objects {
		if object.Key == expected {
			return true
		}
	}
	return false
}
