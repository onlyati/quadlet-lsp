package data

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Every Condition property must have an Assert pair and vice versa.
func TestUnitConditionsAndAsserts(t *testing.T) {
	conditions := []string{}
	asserts := []string{}
	seen := map[string]struct{}{}

	for _, p := range PropertiesMap["Unit"] {
		assert.NotContains(t, seen, p.Label, "duplicated property")
		seen[p.Label] = struct{}{}
		assert.NotEmpty(t, strings.Join(p.Hover, ""), "%s has no hover", p.Label)

		if name, ok := strings.CutPrefix(p.Label, "Condition"); ok {
			conditions = append(conditions, name)
		}
		if name, ok := strings.CutPrefix(p.Label, "Assert"); ok {
			asserts = append(asserts, name)
		}
	}

	assert.Len(t, conditions, 38)
	assert.ElementsMatch(t, conditions, asserts)
}
