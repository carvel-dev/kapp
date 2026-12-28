// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package tools

import (
	"testing"

	ctlcap "carvel.dev/kapp/pkg/kapp/clusterapply"
	ctldiff "carvel.dev/kapp/pkg/kapp/diff"
	ctlres "carvel.dev/kapp/pkg/kapp/resources"
	"github.com/stretchr/testify/require"
)

func TestDiffChangeViewApplyOpForAnnotatedResources(t *testing.T) {
	tests := map[string]ctlcap.ClusterChangeApplyOp{
		"noop":   ctlcap.ClusterChangeApplyOpNoop,
		"exists": ctlcap.ClusterChangeApplyOpExists,
	}

	for ann, expected := range tests {
		t.Run(ann, func(t *testing.T) {
			res := ctlres.MustNewResourceFromBytes([]byte(`
apiVersion: v1
kind: ConfigMap
metadata:
  name: foo
  annotations:
    kapp.k14s.io/` + ann + `: ""
`))
			change := ctldiff.NewChange(nil, res, nil, nil, ctldiff.ChangeOpts{})
			require.Equal(t, expected, DiffChangeView{change}.ApplyOp())
		})
	}
}
