// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"errors"

	"github.com/mendixlabs/mxcli/mdl/ast"
	"github.com/mendixlabs/mxcli/mdl/types"
)

// importMappingSchemaErrors predicts exec's refusal of an import mapping that
// names what its JSON structure does not have: a step of its `root` path
// (ako/mxcli#3085) or a member inside the mapping (ako/mxcli#3084). check -p validated the attribute side of each line and not
// the JSON side, so "All references valid" was followed by exec's refusal.
//
// It dry-builds the element tree exactly as exec does (the builder only reads)
// and reports the schemaMemberError it returns, nothing else. A structure the
// script creates is indexed from its statement, as exec will store it.
func importMappingSchemaErrors(ctx *ExecContext, sc *scriptContext, s *ast.CreateImportMappingStmt) []string {
	if s.SchemaKind != "JSON_STRUCTURE" || s.SchemaRef.Module == "" || s.RootElement == nil {
		return nil
	}
	var idx *jsonSchemaIndex
	if js := sc.jsonStructures[s.SchemaRef.String()]; js != nil {
		elems, err := types.BuildJsonElementsFromSnippet(js.JsonSnippet, js.CustomNameMap, js.CustomItemNameMap)
		if err != nil {
			return nil
		}
		idx = newJSONSchemaIndex(elems)
	} else {
		resolved, err := resolveJsonStructureSource(ctx.Backend, s.SchemaRef)
		if err != nil {
			return nil
		}
		idx = resolved
	}
	if idx == nil || !idx.resolvable() {
		return nil
	}
	var err error
	rootPath := ""
	if s.SchemaRoot != "" {
		// The `root a/b` path, resolved as exec resolves it (ako/mxcli#3085:
		// `root contentz` passed check and exec refused it).
		je, err := resolveSchemaRoot(idx, s.SchemaRoot)
		var member *schemaMemberError
		if errors.As(err, &member) {
			return []string{member.Error()}
		}
		if err != nil {
			return nil
		}
		rootPath = je.Path
	}
	_, err = buildImportMappingElementModel(s.Name.Module, s.RootElement, "", rootPath, ctx.Backend, idx, true)
	var member *schemaMemberError
	if errors.As(err, &member) {
		return []string{member.Error()}
	}
	return nil
}
