// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"fmt"
	"testing"
)

// ako/mxcli#3083: `import from mapping` with a misspelt mapping name passed
// check -p ("All references valid") while exec refused it ("import mapping not
// found"), so check and exec disagreed. An unknown microflow in a call in the
// same body was already reported.
func TestImportFromMappingName_Resolved_3083(t *testing.T) {
	const flow = `create or modify microflow MyFirstModule.MF_3083 ( $P: string )
begin
  $R = import from mapping %s($P);
end;
`
	misspelt := "mdl 1;\n" + imm1418Prelude + imm1418Mapping +
		fmt.Sprintf(flow, "MyFirstModule.IMM_Dx")
	exec, _, dir := openPedAppCopy(t)
	assertAgree(t, exec, dir, misspelt, "import mapping not found")

	// Controls: the mapping by its name, created earlier in the same script,
	// and one the project already has.
	exec, _, dir = openPedAppCopy(t)
	assertAgree(t, exec, dir, "mdl 1;\n"+imm1418Prelude+imm1418Mapping+fmt.Sprintf(flow, "MyFirstModule.IMM_D"), "")
	assertAgree(t, exec, dir, "mdl 1;\n"+fmt.Sprintf(flow, "MyFirstModule.IMM_D"), "")
}
