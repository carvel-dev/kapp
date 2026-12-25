// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package diff

import (
	"testing"

	ctlres "carvel.dev/kapp/pkg/kapp/resources"
	"github.com/stretchr/testify/require"
)

func TestVersionedResource_UpdateAffected_ExplicitRefWithoutTemplateRules(t *testing.T) {
	job := ctlres.MustNewResourceFromBytes([]byte(`
apiVersion: batch/v1
kind: Job
metadata:
  name: foo-job-ver-2
  annotations:
    kapp.k14s.io/versioned: ""
`))

	deployment := ctlres.MustNewResourceFromBytes([]byte(`
apiVersion: apps/v1
kind: Deployment
metadata:
  name: simple-app
  annotations:
    kapp.k14s.io/versioned-explicit-ref: |
      apiVersion: batch/v1
      kind: Job
      name: foo-job
`))

	// No template rules match a Job, but explicit refs should still be updated
	err := VersionedResource{job, nil}.UpdateAffected([]ctlres.Resource{deployment})
	require.NoError(t, err)

	objRef, err := NewExplicitVersionedRef(explicitReferenceKey,
		deployment.Annotations()[explicitReferenceKey]).AsObjectRef()
	require.NoError(t, err)
	require.Equal(t, "foo-job-ver-2", objRef["name"])
}
