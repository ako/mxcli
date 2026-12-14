// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"fmt"
	"testing"
)

// ako/mxcli#3085: an import mapping's `root` path that the JSON structure does
// not have passed check -p, while exec refused it ('"contentz" is not a member
// of the schema at (Object); available: content').
func TestImportMappingRoot_Resolved_3085(t *testing.T) {
	exec, dir := openImportMappingFixture(t)
	assertAgree(t, exec, dir, fmt.Sprintf(immJSONMapping, "root contentz", "name"), `"contentz" is not a member of the schema at (Object); available: content`)
	assertAgree(t, exec, dir, fmt.Sprintf(immJSONMapping, "root content", "name"), "")
}
