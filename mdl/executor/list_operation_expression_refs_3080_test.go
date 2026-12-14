// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"fmt"
	"strings"
	"testing"
)

// ako/mxcli#3080: the expression of a find or filter (`where …`) and of an
// aggregate (`any/all … where`, `sum … of`, `reduce … using`) was not resolved
// by check -p --references. Measured on 11.12.8, each of these passed check,
// was written by exec, and failed the build: CE0117 for a misspelt attribute
// of $currentObject, CE0109 for an undefined variable. A bare misspelt name in
// a filter's `where` was refused by exec's builder while check passed it.
const listExprFlow = `mdl 1;
create module B3080;
create persistent entity B3080.Ord (Number: String(20), Total: Decimal, Paid: Boolean);
create or modify microflow B3080.F ($l: List of B3080.Ord) returns Boolean
begin
  %s
  return true;
end;
`

func TestListOperationExpression_Refused_3080(t *testing.T) {
	cases := []struct{ stmt, want string }{
		{"$m = filter $l where $currentObject/Numbr = 'x';", `B3080.Ord has no attribute "Numbr"`},
		{"$m = find $l where $currentObject/Numbr = 'x';", `B3080.Ord has no attribute "Numbr"`},
		{"$m = filter $l where Numbr = 'x';", `"Numbr" is not an attribute or association of B3080.Ord`},
		{"$m = any $l where $currentObject/Numbr = 'x';", `B3080.Ord has no attribute "Numbr"`},
		{"$m = all $l where $currentObject/Paidd;", `B3080.Ord has no attribute "Paidd"`},
		{"$m = sum $l of $currentObject/Totl;", `B3080.Ord has no attribute "Totl"`},
		{"$m = reduce $l from '' as String using $currentResult + $currentObject/Numbr;", `B3080.Ord has no attribute "Numbr"`},
		{"$m = find $l where $currentObject/Number = $NoSuchVar;", "reads $NoSuchVar"},
		{"$m = filter $l where $UndefinedVarX;", "reads $UndefinedVarX"},
	}
	for _, c := range cases {
		t.Run(c.stmt, func(t *testing.T) {
			exec, _, dir := openPedAppCopy(t)
			got := strings.Join(agreeCheck(t, exec, dir, fmt.Sprintf(listExprFlow, c.stmt)), "\n")
			if !strings.Contains(got, c.want) {
				t.Errorf("check -p must refuse with %q, reported:\n%s", c.want, got)
			}
		})
	}
}

// The spellings mxbuild builds stay clean, $currentResult in a reduce included.
func TestListOperationExpression_ControlsAccepted_3080(t *testing.T) {
	stmts := []string{
		"$m = filter $l where $currentObject/Number = 'x';",
		"$m = filter $l where Number = 'x' and Paid;",
		"$m = find $l where $currentObject/Total > 1;",
		"$m = any $l where $currentObject/Paid;",
		"$m = sum $l of $currentObject/Total * 2;",
		"$m = reduce $l from '' as String using $currentResult + $currentObject/Number;",
	}
	for _, stmt := range stmts {
		t.Run(stmt, func(t *testing.T) {
			exec, _, dir := openPedAppCopy(t)
			if got := agreeCheck(t, exec, dir, fmt.Sprintf(listExprFlow, stmt)); len(got) != 0 {
				t.Errorf("control must check clean, reported:\n%s", strings.Join(got, "\n"))
			}
		})
	}
}
