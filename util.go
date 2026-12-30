package event

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
)

// MatchNodePath check for a string.
//
// From the gookit/goutil/strutil.MatchNodePath()
//
// Use on pattern:
//   - `*` match any to sep
//   - `**` match any to end. only allow at start or end on pattern.
func matchNodePath(pattern, s string, sep string) bool {
	if pattern == Wildcard {
		return true
	}

	i := strings.Index(pattern, AllNode)
	mixed := i >= 0 && (i == 0 || i == len(pattern)-2) &&
		strings.Count(pattern, AnyNode) > 2 && strings.LastIndex(pattern, AllNode) == i
	if i >= 0 && !mixed {
		if i == 0 { // at start
			return strings.HasSuffix(s, pattern[2:])
		}
		return strings.HasPrefix(s, pattern[:len(pattern)-2])
	}

	// Literal names need no glob matching. Keep the path conversion for
	// slashes, which can occur when callers supply an Event directly.
	if !strings.ContainsAny(pattern, "*?[\\/") && !strings.Contains(s, "/") {
		return pattern == s
	}

	// eg: "eve.some.*.*" -> match "eve.some.thing.run" "eve.some.thing.do"
	pattern = strings.Replace(pattern, sep, "/", -1)
	s = strings.Replace(s, sep, "/", -1)
	if mixed {
		// path.Match treats ** like *. Expand it to cover the extra segments
		// so each single star still matches only within its own segment.
		if extra := strings.Count(s, "/") - strings.Count(pattern, "/"); extra > 0 {
			pattern = strings.Replace(pattern, AllNode, AnyNode+strings.Repeat("/*", extra), 1)
		}
	}
	ok, err := path.Match(pattern, s)
	if err != nil {
		ok = false
	}
	return ok
}

// regex for check good event name.
var goodNameReg = regexp.MustCompile(`^[a-zA-Z][\w-.*]*$`)

// goodName check event name is valid.
func goodName(name string, isReg bool) string {
	name, err := goodNameOrErr(name, isReg)
	if err != nil {
		panic(err)
	}
	return name
}

// goodNameOrErr check event name is valid.
func goodNameOrErr(name string, isReg bool) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("event: the event name cannot be empty")
	}

	// on add listener
	if isReg {
		// "**" is only supported at the beginning or end of a pattern.
		// A middle segment such as "app.**.create" would register fine
		// but never match, so reject it instead of failing silently.
		if strings.Contains(name, "."+AllNode+".") {
			return name, errors.New(`event: "**" can only be used at the beginning or end of the name: ` + name)
		}
		if name == AllNode || name == Wildcard {
			return Wildcard, nil
		}
		if strings.HasPrefix(name, AllNode) {
			return name, nil
		}
	}

	if !goodNameReg.MatchString(name) {
		return name, errors.New(`event: name is invalid, must match regex:` + goodNameReg.String())
	}
	return name, nil
}

func panicf(format string, args ...any) {
	panic(fmt.Sprintf(format, args...))
}
