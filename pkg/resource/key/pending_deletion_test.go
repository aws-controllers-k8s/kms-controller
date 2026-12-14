// Copyright Amazon.com Inc. or its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License"). You may
// not use this file except in compliance with the License. A copy of the
// License is located at
//
//     http://aws.amazon.com/apache2.0/
//
// or in the "license" file accompanying this file. This file is distributed
// on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either
// express or implied. See the License for the specific language governing
// permissions and limitations under the License.

package key

import (
	"context"
	"errors"
	"testing"

	ackcompare "github.com/aws-controllers-k8s/runtime/pkg/compare"
	ackrequeue "github.com/aws-controllers-k8s/runtime/pkg/requeue"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	svcapitypes "github.com/aws-controllers-k8s/kms-controller/apis/v1alpha1"
)

func keyWithState(state *string) *resource {
	return &resource{ko: &svcapitypes.Key{
		Status: svcapitypes.KeyStatus{KeyState: state},
	}}
}

func Test_keyIsPendingDeletion(t *testing.T) {
	cases := map[string]struct {
		state *string
		want  bool
	}{
		"nil":                    {nil, false},
		"Enabled":                {aws.String("Enabled"), false},
		"Disabled":               {aws.String("Disabled"), false},
		"PendingDeletion":        {aws.String("PendingDeletion"), true},
		"PendingReplicaDeletion": {aws.String("PendingReplicaDeletion"), true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, keyIsPendingDeletion(keyWithState(tc.state)))
		})
	}
}

func Test_customUpdate_requeuesWhenPendingDeletion(t *testing.T) {
	rm := &resourceManager{}
	latest := keyWithState(aws.String("PendingDeletion"))
	delta := ackcompare.NewDelta()
	delta.Add("Spec.Tags", nil, nil)

	updated, err := rm.customUpdate(context.TODO(), keyWithState(nil), latest, delta)

	assert.Nil(t, updated)
	var requeueErr *ackrequeue.RequeueNeededAfter
	require.True(t, errors.As(err, &requeueErr))
	assert.Contains(t, err.Error(), "PendingDeletion")
}
