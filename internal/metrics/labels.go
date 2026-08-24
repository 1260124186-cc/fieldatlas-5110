package metrics

import "strings"

func NormalizeName(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
func AddAll(r *Registry, names ...string) {
	for _, name := range names {
		if NormalizeName(name) != "" {
			r.Inc(NormalizeName(name))
		}
	}
}
