// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"fmt"
	"testing"
)

// ako/mxcli#3087: a grant's member list on an entity created in the same
// script was not resolved: `grant read *, write ("Keyx")` passed check -p, and
// exec refused it at the grant, after the module, role and entity were written.
// The same slip on a stored entity was already reported.
func TestGrantMembersOnScriptEntity_Resolved_3087(t *testing.T) {
	const src = `mdl 1;
create module ZzProbe3087;
create module role ZzProbe3087.Admin;
create or modify persistent entity ZzProbe3087.Thing ( Key: String(200), Note: String(200), created: AutoCreatedDate );
grant %s on entity ZzProbe3087.Thing to ZzProbe3087.Admin;
`
	for _, rights := range []string{`read *, write ("Keyx")`, `read ("Keyx")`} {
		t.Run(rights, func(t *testing.T) {
			exec, _, dir := openPedAppCopy(t)
			assertAgree(t, exec, dir, fmt.Sprintf(src, rights), "entity ZzProbe3087.Thing has no member(s) Keyx")
		})
	}
	// Controls: the declared names.
	for _, rights := range []string{`read *, write ("Key")`, `read ("Key", Note)`} {
		t.Run("control "+rights, func(t *testing.T) {
			exec, _, dir := openPedAppCopy(t)
			assertAgree(t, exec, dir, fmt.Sprintf(src, rights), "")
		})
	}
}
