package app

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

// ignore is a list of patterns in .gitignore's syntax: blank lines and
// #-comments skipped; ! re-includes; a trailing / matches directories only;
// a pattern with a / before its end is anchored to the root, else it
// matches at any depth; *, ? and [] within a name, ** across names.
type ignore struct {
	rules []rule
}

type rule struct {
	re      *regexp.Regexp
	negate  bool
	dirOnly bool
}

func parseIgnore(r io.Reader) (*ignore, error) {
	ig := &ignore{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") {
			continue
		}
		// Trailing spaces go, unless escaped.
		for strings.HasSuffix(line, " ") && !strings.HasSuffix(line, "\\ ") {
			line = line[:len(line)-1]
		}
		if line == "" {
			continue
		}
		var ru rule
		if strings.HasPrefix(line, "!") {
			ru.negate, line = true, line[1:]
		} else if strings.HasPrefix(line, "\\!") || strings.HasPrefix(line, "\\#") {
			line = line[1:]
		}
		if strings.HasSuffix(line, "/") {
			ru.dirOnly, line = true, strings.TrimSuffix(line, "/")
		}
		if line == "" {
			continue
		}
		anchored := strings.Contains(line, "/")
		line = strings.TrimPrefix(line, "/")
		expr := globRegexp(line)
		if anchored {
			expr = "^" + expr + "$"
		} else {
			expr = "^(?:.*/)?" + expr + "$"
		}
		re, err := regexp.Compile(expr)
		if err != nil {
			continue // a pattern git would not match either
		}
		ru.re = re
		ig.rules = append(ig.rules, ru)
	}
	return ig, sc.Err()
}

// globRegexp is a glob as a regular expression: ** across names, * and ?
// within one, [...] as a class.
func globRegexp(g string) string {
	var b strings.Builder
	for i := 0; i < len(g); i++ {
		c := g[i]
		switch {
		case strings.HasPrefix(g[i:], "**/"):
			b.WriteString("(?:.*/)?")
			i += 2
		case strings.HasPrefix(g[i:], "/**") && i+3 == len(g):
			b.WriteString("/.*")
			i += 2
		case strings.HasPrefix(g[i:], "**"):
			b.WriteString(".*")
			i++
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		case c == '[':
			j := strings.IndexByte(g[i+1:], ']')
			if j < 0 {
				b.WriteString(`\[`)
				continue
			}
			class := g[i+1 : i+1+j]
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}
			b.WriteString("[" + strings.ReplaceAll(class, `\`, `\\`) + "]")
			i += j + 1
		case c == '\\' && i+1 < len(g):
			i++
			b.WriteString(regexp.QuoteMeta(string(g[i])))
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return b.String()
}

// match reports whether the rules exclude path (slash-separated, relative to
// the root): the last rule that matches decides; once a directory above it
// is excluded, nothing re-includes it (as in git).
func (ig *ignore) match(path string) bool {
	if ig == nil || len(ig.rules) == 0 {
		return false
	}
	parts := strings.Split(path, "/")
	for i := 1; i < len(parts); i++ {
		if ig.decide(strings.Join(parts[:i], "/"), true) {
			return true
		}
	}
	return ig.decide(path, false)
}

func (ig *ignore) decide(path string, dir bool) bool {
	out := false
	for _, r := range ig.rules {
		if r.dirOnly && !dir {
			continue
		}
		if r.re.MatchString(path) {
			out = !r.negate
		}
	}
	return out
}

// hasNegations reports whether .impulseignore carries any explicit `!`
// re-include rules (used to allow overriding .gitignore for prebuilt assets
// like !dist/ or !edge/public/** without weakening default .gitignore safety).
func (ig *ignore) hasNegations() bool {
	if ig == nil {
		return false
	}
	for _, r := range ig.rules {
		if r.negate {
			return true
		}
	}
	return false
}

// explicitlyIncluded reports whether a git-ignored path is explicitly
// re-included by a `!` rule in .impulseignore (matching either the file itself
// or an ancestor directory) and not subsequently re-excluded by .impulseignore.
func (ig *ignore) explicitlyIncluded(path string) bool {
	if ig == nil || len(ig.rules) == 0 || ig.match(path) {
		return false
	}
	parts := strings.Split(path, "/")
	for _, r := range ig.rules {
		if !r.negate {
			continue
		}
		if !r.dirOnly && r.re.MatchString(path) {
			return true
		}
		for i := 1; i < len(parts); i++ {
			if r.re.MatchString(strings.Join(parts[:i], "/")) {
				return true
			}
		}
	}
	return false
}
