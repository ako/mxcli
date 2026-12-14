// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"fmt"
	"strings"
	"testing"
)

// ako/mxcli#3079: `retrieve $x from $obj/Module.Assoc` with a misspelt
// association passed check -p ("All references valid"), on a parameter and on
// $currentUser alike. Measured on 11.12.8, exec writes it and mx check reports
// CE1613 "The selected association 'System.UserRolez' no longer exists.".
func TestRetrieveOverMissingAssociation_Refused_3079(t *testing.T) {
	const flow = "mdl 1;\ncreate or modify microflow MyFirstModule.F3079 ($U: System.User) returns Boolean\nbegin\n  %s\n  return true;\nend;\n"
	cases := []struct{ stmt, want string }{
		{"retrieve $R from $U/System.UserRolez;", "there is no association System.UserRolez"},
		{"retrieve $R from $currentUser/System.UserRolez;", "there is no association System.UserRolez"},
	}
	for _, c := range cases {
		t.Run(c.stmt, func(t *testing.T) {
			exec, _, dir := openPedAppCopy(t)
			got := strings.Join(agreeCheck(t, exec, dir, fmt.Sprintf(flow, c.stmt)), "\n")
			if !strings.Contains(got, c.want) {
				t.Errorf("check -p must refuse with %q, reported:\n%s", c.want, got)
			}
		})
	}
	// Controls: the association by its name, from a parameter and $currentUser.
	for _, stmt := range []string{"retrieve $R from $U/System.UserRoles;", "retrieve $R from $currentUser/System.UserRoles;"} {
		t.Run("control "+stmt, func(t *testing.T) {
			exec, _, dir := openPedAppCopy(t)
			if got := agreeCheck(t, exec, dir, fmt.Sprintf(flow, stmt)); len(got) != 0 {
				t.Errorf("control must check clean, reported:\n%s", strings.Join(got, "\n"))
			}
		})
	}
}
