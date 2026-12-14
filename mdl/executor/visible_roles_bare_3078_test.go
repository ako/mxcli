// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"fmt"
	"testing"
)

// ako/mxcli#3078: `Visible: roles (NoSuchRoleAtAll)` — a module role without
// its module — passed check -p, and exec stored the name as written. Measured
// on 11.12.8, a stored bare name makes the project unloadable even for a real
// role (`roles (User)` on a MyFirstModule page): mx check stops with
// StorageLoadException "The text 'User' is not a valid ModuleRoleIdentifier".
// check and exec now both refuse it.
func TestVisibleRolesBareName_Refused_3078(t *testing.T) {
	const page = "mdl 1;\ncreate or modify page MyFirstModule.Roles3078 (Title: 'x', Layout: Atlas_Core.Atlas_Default) {\n" +
		"  container c1 (Visible: roles (%s)) { dynamictext t1 (Content: 'x') }\n};"
	for _, role := range []string{"NoSuchRoleAtAll", "User"} {
		t.Run(role, func(t *testing.T) {
			exec, _, dir := openPedAppCopy(t)
			assertAgree(t, exec, dir, fmt.Sprintf(page, role), "a module role is named with its module")
		})
	}
	// Control: the qualified name.
	exec, _, dir := openPedAppCopy(t)
	assertAgree(t, exec, dir, fmt.Sprintf(page, "MyFirstModule.User"), "")
}
