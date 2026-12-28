// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package resources_test

import (
	"testing"

	ctlres "carvel.dev/kapp/pkg/kapp/resources"
	"github.com/stretchr/testify/require"
)

func TestResourceFilterCombinesBoolFilterWithOtherFilters(t *testing.T) {
	configMap := ctlres.MustNewResourceFromBytes([]byte("{apiVersion: v1, kind: ConfigMap, metadata: {name: foo}}"))
	secret := ctlres.MustNewResourceFromBytes([]byte("{apiVersion: v1, kind: Secret, metadata: {name: foo}}"))

	boolFilter, err := ctlres.NewBoolFilterFromString(`{"resource":{"names":["foo"]}}`)
	require.NoError(t, err)

	filter := ctlres.ResourceFilter{BoolFilter: boolFilter}
	require.True(t, filter.Matches(configMap))
	require.True(t, filter.Matches(secret))

	filter.Kinds = []string{"ConfigMap"}
	require.True(t, filter.Matches(configMap))
	require.False(t, filter.Matches(secret))

	filter.Names = []string{"bar"}
	require.False(t, filter.Matches(configMap))
}
