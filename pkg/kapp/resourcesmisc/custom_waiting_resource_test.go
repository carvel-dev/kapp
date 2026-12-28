// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package resourcesmisc_test

import (
	"testing"
	"time"

	ctlconf "carvel.dev/kapp/pkg/kapp/config"
	ctlres "carvel.dev/kapp/pkg/kapp/resources"
	ctlresm "carvel.dev/kapp/pkg/kapp/resourcesmisc"
	"github.com/stretchr/testify/require"
)

func TestCustomWaitingResourceTimeoutPerCondition(t *testing.T) {
	const timeout = 10 * time.Millisecond

	conditionMatchers := []ctlconf.WaitRuleConditionMatcher{
		{Type: "Failing", Status: "True", Timeout: timeout.String()},
		{Type: "Ready", Status: "False", Timeout: timeout.String()},
	}

	for _, condition := range []string{`{type: Failing, status: "True"}`, `{type: Ready, status: "False"}`} {
		t.Run(condition, func(t *testing.T) {
			res := ctlres.MustNewResourceFromBytes([]byte(`
apiVersion: example.com/v1
kind: Example
metadata: {name: foo}
status:
  conditions: [` + condition + `]`))

			waitingRes := ctlresm.NewCustomWaitingResource(res, []ctlconf.WaitRule{{
				ResourceMatchers:  []ctlconf.ResourceMatcher{{AllMatcher: &ctlconf.AllMatcher{}}},
				ConditionMatchers: conditionMatchers,
			}})

			require.False(t, waitingRes.IsDoneApplying().Done)
			time.Sleep(2 * timeout)

			state := waitingRes.IsDoneApplying()
			require.True(t, state.Done, state.Message)
			require.False(t, state.Successful)
		})
	}
}
