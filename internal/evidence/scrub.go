package evidence

import (
	"regexp"
	"strings"
)

// Scrub replaces private text (home folder, user name, own addresses) in
// every free-text field. Error messages from Windows often contain them.
// secrets maps the text to its replacement; matching ignores case.
func (r *Report) Scrub(secrets map[string]string) {
	type rule struct {
		re *regexp.Regexp
		to string
	}
	var rules []rule
	keys := make([]string, 0, len(secrets))
	for k := range secrets {
		if len(k) >= 3 {
			keys = append(keys, k)
		}
	}
	// Longest first, so that a home folder goes before the user name in it.
	for i := range keys {
		for j := i + 1; j < len(keys); j++ {
			if len(keys[j]) > len(keys[i]) {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
		rules = append(rules, rule{regexp.MustCompile(`(?i)` + regexp.QuoteMeta(keys[i])), strings.ReplaceAll(secrets[keys[i]], "$", "$$")})
	}
	clean := func(s *string) {
		for _, x := range rules {
			*s = x.re.ReplaceAllString(*s, x.to)
		}
	}
	for i := range r.Checks {
		c := &r.Checks[i]
		clean(&c.Control.Detail)
		clean(&c.Box.Detail)
		clean(&c.Reason)
	}
	for _, l := range [][]string{r.Problems, r.Conditions.Notes, r.Conditions.Policy} {
		for i := range l {
			clean(&l[i])
		}
	}
	clean(&r.Verdict)
}
