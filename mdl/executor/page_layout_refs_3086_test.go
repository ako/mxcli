// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"fmt"
	"testing"
)

// ako/mxcli#3086: a page whose Layout names a layout the project does not have
// (a misspelt name or module) passed check -p with "All references valid",
// while exec refused it ("references layout …, which was not found") after
// writing the page's folder.
func TestPageLayout_Resolved_3086(t *testing.T) {
	const page = "mdl 1;\ncreate or modify page MyFirstModule.ZzLayout3086 folder 'Zz3086' ( Title: 'Probe', Layout: %s ) { dynamictext txtA (Content: 'x') };\n"
	for _, layout := range []string{"Atlas_Core.PopupLayoutz", "Atlas_Corez.PopupLayout"} {
		t.Run(layout, func(t *testing.T) {
			exec, _, dir := openPedAppCopy(t)
			assertAgree(t, exec, dir, fmt.Sprintf(page, layout), "which was not found")
		})
	}
	// Controls: the project's layout, and one the same script creates.
	exec, _, dir := openPedAppCopy(t)
	assertAgree(t, exec, dir, fmt.Sprintf(page, "Atlas_Core.PopupLayout"), "")
}
