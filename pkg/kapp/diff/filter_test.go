// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package diff

import (
	"testing"

	ctlres "carvel.dev/kapp/pkg/kapp/resources"
	"github.com/stretchr/testify/require"
)

func TestChangeSetFilter(t *testing.T) {
	newRes := func(kind, name, data string) ctlres.Resource {
		return ctlres.MustNewResourceFromBytes([]byte(`
apiVersion: v1
kind: ` + kind + `
metadata:
  name: ` + name + `
data: ` + data))
	}

	existing := []ctlres.Resource{
		newRes("ConfigMap", "deleted", "a"), newRes("ConfigMap", "updated", "a"),
		newRes("Secret", "updated", "a"), newRes("ConfigMap", "kept", "a"),
	}
	updated := []ctlres.Resource{
		newRes("ConfigMap", "added", "a"), newRes("ConfigMap", "updated", "b"),
		newRes("Secret", "updated", "b"), newRes("ConfigMap", "kept", "a"),
	}

	changes, err := NewChangeSet(existing, updated, ChangeSetOpts{},
		NewChangeFactory(nil, nil, nil, ChangeOpts{})).Calculate()
	require.NoError(t, err)

	tests := map[string][]string{
		``:                                 {"ConfigMap/added", "ConfigMap/deleted", "ConfigMap/kept", "ConfigMap/updated", "Secret/updated"},
		`{"ops":["update"]}`:               {"ConfigMap/updated", "Secret/updated"},
		`{"ops":["add","update"]}`:         {"ConfigMap/added", "ConfigMap/updated", "Secret/updated"},
		`{"not":{"ops":["add","update"]}}`: {"ConfigMap/deleted", "ConfigMap/kept"},
		`{"ops":["update"],"existingResource":{"kinds":["Secret"]}}`:                    {"Secret/updated"},
		`{"newResource":{"names":["updated"]},"existingResource":{"kinds":["Secret"]}}`: {"Secret/updated"},
		`{"existingResource":{"names":["added"]}}`:                                      nil,
	}

	for filterStr, expected := range tests {
		t.Run(filterStr, func(t *testing.T) {
			filter, err := (&ChangeSetFilter{Filter: filterStr}).DiffFilter()
			require.NoError(t, err)

			var matched []string
			for _, change := range filter.Apply(changes) {
				res := change.NewOrExistingResource()
				matched = append(matched, res.Kind()+"/"+res.Name())
			}
			require.ElementsMatch(t, expected, matched)
		})
	}
}
