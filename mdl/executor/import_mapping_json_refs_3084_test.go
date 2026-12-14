// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"fmt"
	"testing"
)

// A JSON structure and entity the project already has, as the reports' were
// (Marketplace documents): an object with an array `content` of items.
const immJSONSetup = `mdl 1;
create json structure MyFirstModule.JSON_List3084 sample '{"content": [{"resourceId": "r1", "name": "n1"}]}';
create persistent entity MyFirstModule.Item3084 ( ResourceId: string, Name: string );
`

const immJSONMapping = `mdl 1;
create or modify import mapping MyFirstModule.IMM_3084 with json structure MyFirstModule.JSON_List3084 %s
{ create MyFirstModule.Item3084 { ResourceId = resourceId, Name = %s } };
`

func openImportMappingFixture(t *testing.T) (*Executor, string) {
	t.Helper()
	exec, out, dir := openPedAppCopy(t)
	if err := agreeExec(t, exec, immJSONSetup); err != nil {
		t.Fatalf("setup: %v\n%s", err, out.String())
	}
	return exec, dir
}

// ako/mxcli#3084: a JSON member name inside an import mapping that the JSON
// structure does not have passed check -p ("All references valid"), while
// exec refused it ('"namex" is not a member of the JSON structure').
func TestImportMappingJSONMember_Resolved_3084(t *testing.T) {
	exec, dir := openImportMappingFixture(t)
	assertAgree(t, exec, dir, fmt.Sprintf(immJSONMapping, "root content", "namex"), `"namex" is not a member of the JSON structure`)
	// Control: the member by its name.
	assertAgree(t, exec, dir, fmt.Sprintf(immJSONMapping, "root content", "name"), "")
}

// The same misspelling against a structure the script itself creates is
// judged from the statement, as exec stores it.
func TestImportMappingJSONMember_ScriptStructure_3084(t *testing.T) {
	const src = `mdl 1;
create json structure MyFirstModule.JSON_Own3084 sample '{"code": "NL", "name": "Netherlands"}';
create persistent entity MyFirstModule.Country3084 ( Code: string, Name: string );
create import mapping MyFirstModule.IMM_Own3084 with json structure MyFirstModule.JSON_Own3084
{ create MyFirstModule.Country3084 { Code = code, Name = %s } };
`
	exec, _, dir := openPedAppCopy(t)
	assertAgree(t, exec, dir, fmt.Sprintf(src, "namex"), `"namex" is not a member of the JSON structure`)
	exec, _, dir = openPedAppCopy(t)
	assertAgree(t, exec, dir, fmt.Sprintf(src, "name"), "")
}
