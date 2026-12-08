// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package iam

import (
 "testing"

 awstypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
 "github.com/aws/aws-sdk-go-v2/aws"
 "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestOIDCContextProviderRoundTrip(t *testing.T) {
 input := []any{map[string]any{
  "subject_source_key": "sub",
  "subject_type_value": "workload",
  "subject_type_source_key": "",
  "key_definition": schema.NewSet(schema.HashResource(resourceOpenIDConnectProvider().SchemaMap()["context_provider"].Elem.(*schema.Resource).Schema["key_definition"].Elem.(*schema.Resource)), []any{
   map[string]any{"source_key":"environment","target_key":"environment"},
  }),
 }}
 expanded := expandOIDCContextProvider(input)
 if aws.ToString(expanded.SubjectSourceKey) != "sub" || len(expanded.KeyDefinitionList) != 1 {
  t.Fatalf("unexpected expansion: %#v", expanded)
 }
 flattened := flattenOIDCContextProvider(expanded)
 if len(flattened) != 1 { t.Fatalf("unexpected flatten: %#v", flattened) }
}

func TestOIDCContextProviderFlattenNil(t *testing.T) {
 if got := flattenOIDCContextProvider((*awstypes.ContextProvider)(nil)); got != nil {
  t.Fatalf("expected nil, got %#v", got)
 }
}
