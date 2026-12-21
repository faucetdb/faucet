package server

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

var basePathPattern = regexp.MustCompile(`^(/[A-Za-z0-9._~-]+)+$`)

// NormalizeBasePath validates a deployment prefix and represents root as empty.
func NormalizeBasePath(value string) (string, error) {
	if value == "" || value == "/" {
		return "", nil
	}
	value = strings.TrimSuffix(value, "/")
	if !basePathPattern.MatchString(value) {
		return "", fmt.Errorf("invalid HTTP base path %q", value)
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == "." || segment == ".." {
			return "", fmt.Errorf("invalid HTTP base path %q", value)
		}
	}
	return value, nil
}

func mountBasePath(prefix string, next http.Handler) http.Handler {
	if prefix == "" || prefix == "/" {
		return next
	}
	stripped := http.StripPrefix(prefix, next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == prefix {
			target := prefix + "/"
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusPermanentRedirect)
			return
		}
		if !strings.HasPrefix(r.URL.Path, prefix+"/") {
			http.NotFound(w, r)
			return
		}
		stripped.ServeHTTP(w, r)
	})
}
