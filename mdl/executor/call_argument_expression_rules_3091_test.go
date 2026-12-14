// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"strings"
	"testing"
)

// ako/mxcli#3091 (mendixlabs/mxcli#2153): a call microflow argument was
// typed (E009) but its names were never resolved, so an undefined variable
// (MDL098) or an unknown function (MDL044) in it passed check — both are
// caught in a declare in the same flow. A nanoflow call's arguments are the
// same expressions.
func TestCallArgumentExpressionRules_3091(t *testing.T) {
	const mf = `create microflow M.T ($Str: String) returns Boolean
begin
  call %s M.Target (Days = %s);
  return true;
end;`
	for _, kind := range []string{"microflow", "nanoflow"} {
		for _, tc := range []struct{ arg, rule string }{
			{"$NoSuchVar", undefinedVariableRule},
			{"length($NoSuchVar)", undefinedVariableRule},
			{"noSuchFunction($Str)", "MDL044"},
			{"length($Str)", ""}, // control
		} {
			src := strings.Replace(strings.Replace(mf, "%s", kind, 1), "%s", tc.arg, 1)
			counts := alterFlowRuleCounts(t, parseMDL(t, src))
			if tc.rule == "" {
				if counts[undefinedVariableRule]+counts["MDL044"] != 0 {
					t.Errorf("call %s (%s): want no violation, got %v", kind, tc.arg, counts)
				}
				continue
			}
			if counts[tc.rule] != 1 {
				t.Errorf("call %s (%s): %s = %d, want 1 (got %v)", kind, tc.arg, tc.rule, counts[tc.rule], counts)
			}
		}
	}
}
