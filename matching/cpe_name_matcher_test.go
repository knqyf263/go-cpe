package matching

import (
	"testing"

	"github.com/knqyf263/go-cpe/common"
)

func TestMatcher(t *testing.T) {
	any, _ := common.NewLogicalValue("ANY")
	na, _ := common.NewLogicalValue("NA")
	vectors := []struct {
		wfn                common.WellFormedName
		wfn2               common.WellFormedName
		expectedIsDisjoint bool
		expectedIsEqual    bool
		expectedIsSubset   bool
		expectedIsSuperset bool
	}{{
		wfn: common.WellFormedName{
			"part":       "a",
			"vendor":     `microsoft`,
			"product":    "internet_explorer",
			"version":    `8\.0\.6001`,
			"update":     "beta",
			"edition":    any,
			"sw_edition": any,
			"target_sw":  any,
			"target_hw":  any,
			"other":      any,
			"language":   "sp2",
		},
		wfn2: common.WellFormedName{
			"part":       "a",
			"vendor":     `microsoft`,
			"product":    "internet_explorer",
			"version":    any,
			"update":     "beta",
			"edition":    any,
			"sw_edition": any,
			"target_sw":  any,
			"target_hw":  any,
			"other":      any,
			"language":   any,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   true,
		expectedIsSuperset: false,
	}, {
		wfn: common.WellFormedName{
			"part":       "a",
			"vendor":     `adobe`,
			"product":    any,
			"version":    `9\.*`,
			"update":     any,
			"edition":    "PalmOS",
			"sw_edition": any,
			"target_sw":  any,
			"target_hw":  any,
			"other":      any,
			"language":   any,
		},
		wfn2: common.WellFormedName{
			"part":       "a",
			"vendor":     any,
			"product":    "reader",
			"version":    `9\.3\.2`,
			"update":     na,
			"edition":    na,
			"sw_edition": any,
			"target_sw":  any,
			"target_hw":  any,
			"other":      any,
			"language":   any,
		},
		expectedIsDisjoint: true,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		wfn: common.WellFormedName{
			"part":       "a",
			"vendor":     `adobe`,
			"product":    "reader",
			"version":    `9\.*`,
			"update":     na,
			"edition":    na,
			"sw_edition": any,
			"target_sw":  any,
			"target_hw":  any,
			"other":      any,
			"language":   any,
		},
		wfn2: common.WellFormedName{
			"part":       "a",
			"vendor":     `adobe`,
			"product":    "reader",
			"version":    `8\.3\.2`,
			"update":     na,
			"edition":    na,
			"sw_edition": any,
			"target_sw":  any,
			"target_hw":  any,
			"other":      any,
			"language":   any,
		},
		expectedIsDisjoint: true,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		wfn: common.WellFormedName{
			"part":       "o",
			"vendor":     `microsoft`,
			"product":    `windows_?`,
			"version":    any,
			"update":     any,
			"edition":    any,
			"sw_edition": `home*`,
			"target_sw":  na,
			"target_hw":  `x64`,
			"other":      na,
			"language":   `en\-us`,
		},
		wfn2: common.WellFormedName{
			"part":       "o",
			"vendor":     `microsoft`,
			"product":    `windows_7`,
			"version":    `6\.1`,
			"update":     "sp1",
			"edition":    any,
			"sw_edition": `home_basic`,
			"target_sw":  na,
			"target_hw":  `x32`,
			"other":      any,
			"language":   `en\-us`,
		},
		expectedIsDisjoint: true,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		wfn: common.WellFormedName{
			"part":       "o",
			"vendor":     `microsoft`,
			"product":    `windows_?`,
			"version":    any,
			"update":     any,
			"edition":    any,
			"sw_edition": `home*`,
			"target_sw":  na,
			"target_hw":  `x64`,
			"other":      na,
			"language":   `en\-us`,
		},
		wfn2: common.WellFormedName{
			"part":       "o",
			"vendor":     `microsoft`,
			"product":    `windows_7`,
			"version":    `6\.1`,
			"update":     "sp1",
			"edition":    any,
			"sw_edition": `home_basic`,
			"target_sw":  na,
			"target_hw":  `x64`,
			"other":      na,
			"language":   `en\-us`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		wfn: common.WellFormedName{
			"part":       "o",
			"vendor":     `microsoft`,
			"product":    `windows_7`,
			"version":    any,
			"update":     any,
			"edition":    any,
			"sw_edition": `home_basic`,
			"target_sw":  na,
			"target_hw":  `x64`,
			"other":      na,
			"language":   `en\-us`,
		},
		wfn2: common.WellFormedName{
			"part":       "o",
			"vendor":     `microsoft`,
			"product":    `windows_7`,
			"version":    any,
			"update":     any,
			"edition":    any,
			"sw_edition": `home_basic`,
			"target_sw":  na,
			"target_hw":  `x64`,
			"other":      na,
			"language":   `en\-us`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    true,
		expectedIsSubset:   true,
		expectedIsSuperset: true,
	}, {
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": `microsoft`,
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `microsoft*`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": na,
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `microsoft`,
		},
		expectedIsDisjoint: true,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "*soft",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `microsoft`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "?icrosoft",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `microsoft`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "?crosoft",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `microsoft`,
		},
		expectedIsDisjoint: true,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "??icrosoft",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `\!\#icrosoft`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "microso??",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `microso\!\#`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "microso??",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `microso\!\#ft`,
		},
		expectedIsDisjoint: true,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "?",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `a`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "???",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `ab`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "?",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `ab`,
		},
		expectedIsDisjoint: true,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		wfn: common.WellFormedName{
			"part":    "a",
			"version": "3",
		},
		wfn2: common.WellFormedName{
			"part":    "a",
			"version": "33.0.1750.126",
		},
		expectedIsDisjoint: true,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		// Regression for issue #3: concrete numeric-prefix values whose
		// shared prefix ends just before an escaped delimiter were wrongly
		// reported as SUPERSET because escapes inside the matched substring
		// were double-counted in leftover.
		wfn: common.WellFormedName{
			"part":    "o",
			"product": "linux_kernel",
			"version": `5\.15\.10`,
		},
		wfn2: common.WellFormedName{
			"part":    "o",
			"product": "linux_kernel",
			"version": `5\.15\.103`,
		},
		expectedIsDisjoint: true,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		// Reverse direction of the case above. Before the fix this direction
		// already returned DISJOINT; the asymmetry was the smoking gun.
		wfn: common.WellFormedName{
			"part":    "o",
			"product": "linux_kernel",
			"version": `5\.15\.103`,
		},
		wfn2: common.WellFormedName{
			"part":    "o",
			"product": "linux_kernel",
			"version": `5\.15\.10`,
		},
		expectedIsDisjoint: true,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		// The original reporter's case in issue #3.
		wfn: common.WellFormedName{
			"part":    "a",
			"version": `4\.4\.1`,
		},
		wfn2: common.WellFormedName{
			"part":    "a",
			"version": `4\.4\.19`,
		},
		expectedIsDisjoint: true,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: false,
	}, {
		// `?` matches zero or one character (NIST IR 7696 §6.3), so the
		// trailing `?` count is an upper bound: 2 trailing `?`s admit a
		// target tail of 1 WFN character.
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "microso??",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `microso\!`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		// Trailing `?` also admits an empty target tail.
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "a?",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": "a",
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		// Two trailing `?`s admit a target tail of exactly one character.
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "a??",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": "ab",
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		// Leading `?` count is likewise an upper bound: 2 leading `?`s
		// admit a target prefix of 1 WFN character.
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "??icrosoft",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `\!icrosoft`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		// Leading `?` also admits an empty target prefix.
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "?a",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": "a",
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		// Trailing `*` correctly admits a target tail that contains
		// escape sequences. Pinned because the `ends == -1` path bypasses
		// the `leftover` checks; the value is therefore unused but still
		// must remain non-negative for future refactors.
		wfn: common.WellFormedName{
			"part":    "o",
			"product": "linux_kernel",
			"version": `5\.15\.*`,
		},
		wfn2: common.WellFormedName{
			"part":    "o",
			"product": "linux_kernel",
			"version": `5\.15\.103`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		// Leading `*` correctly admits a target prefix that contains
		// escape sequences.
		wfn: common.WellFormedName{
			"part":    "o",
			"product": "linux_kernel",
			"version": `*\.103`,
		},
		wfn2: common.WellFormedName{
			"part":    "o",
			"product": "linux_kernel",
			"version": `5\.15\.103`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		// Both ends constrained by `?` counts while target has escape
		// sequences on both sides. Exercises the prefix and tail WFN-
		// character bookkeeping simultaneously.
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "??microsoft??",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `\!\#microsoft\!\#`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		// Single `?` matches a single escaped character in target
		// (one WFN character, two bytes).
		wfn: common.WellFormedName{
			"part":   "o",
			"vendor": "?icrosoft",
		},
		wfn2: common.WellFormedName{
			"part":   "o",
			"vendor": `\.icrosoft`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   false,
		expectedIsSuperset: true,
	}, {
		wfn: common.WellFormedName{
			"part":    "a",
			"vendor":  "Apache",
			"product": "Tomcat",
			"version": `8\.0\.36`,
		},
		wfn2: common.WellFormedName{
			"part":    "a",
			"vendor":  "apache",
			"product": "tomcat",
			"version": `8\.0\.36`,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    true,
		expectedIsSubset:   true,
		expectedIsSuperset: true,
	}, {
		wfn: common.WellFormedName{
			"part":    "a",
			"vendor":  "apache",
			"product": "tomcat",
			"version": `8\.0\.36`,
		},
		wfn2: common.WellFormedName{
			"part":    "a",
			"vendor":  "Apache",
			"product": "Tomcat",
			"version": any,
		},
		expectedIsDisjoint: false,
		expectedIsEqual:    false,
		expectedIsSubset:   true,
		expectedIsSuperset: false,
	},
	}

	var actual bool
	for i, v := range vectors {
		actual = IsDisjoint(v.wfn, v.wfn2)
		if actual != v.expectedIsDisjoint {
			t.Errorf("test %d, IsDisJoint: got %v, want %v", i, actual, v.expectedIsDisjoint)
		}
		actual = IsEqual(v.wfn, v.wfn2)
		if actual != v.expectedIsEqual {
			t.Errorf("test %d, IsEqual: got %v, want %v", i, actual, v.expectedIsEqual)
		}
		actual = IsSubset(v.wfn, v.wfn2)
		if actual != v.expectedIsSubset {
			t.Errorf("test %d, IsSubset: got %v, want %v", i, actual, v.expectedIsSubset)
		}
		actual = IsSuperset(v.wfn, v.wfn2)
		if actual != v.expectedIsSuperset {
			t.Errorf("test %d, IsSuperset: got %v, want %v", i, actual, v.expectedIsSuperset)
		}
	}
}

func TestIsEvenWildcards(t *testing.T) {
	vectors := []struct {
		str      string
		index    int
		expected bool
	}{{
		str:      `abc`,
		index:    2,
		expected: true,
	}, {
		str:      `abc*`,
		index:    3,
		expected: true,
	}, {
		str:      `abc\*`,
		index:    4,
		expected: false,
	}, {
		str:      `abc\\*`,
		index:    5,
		expected: true,
	}, {
		str:      `abc\\\*`,
		index:    6,
		expected: false,
	}, {
		str:      `abc\\def\*`,
		index:    9,
		expected: false,
	},
	}

	for i, v := range vectors {
		actual := IsEvenWildcards(v.str, v.index)
		if actual != v.expected {
			t.Errorf("test %d, Result: got %v, want %v", i, actual, v.expected)
		}
	}
}
