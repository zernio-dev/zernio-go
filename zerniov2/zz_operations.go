package zerniov2

import "strings"

type operation struct {
	method              string
	path                string
	idempotencyRequired bool
	cursor              string
}

func lookupOperation(method string, path string) (operation, bool) {
	requested := strings.Split(strings.Trim(path, "/"), "/")
	best, bestLiterals, found := operation{}, -1, false
	for _, candidate := range operations {
		if candidate.method != method {
			continue
		}
		literals, matches := matchTemplate(candidate.path, requested)
		if matches && literals > bestLiterals {
			best, bestLiterals, found = candidate, literals, true
		}
	}
	return best, found
}

func matchTemplate(template string, requested []string) (int, bool) {
	segments := strings.Split(strings.Trim(template, "/"), "/")
	if len(segments) != len(requested) {
		return 0, false
	}
	literals := 0
	for index, segment := range segments {
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			if requested[index] == "" {
				return 0, false
			}
			continue
		}
		if segment != requested[index] {
			return 0, false
		}
		literals++
	}
	return literals, true
}
