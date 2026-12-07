// Copyright 2026 Codemowers OÜ
// SPDX-License-Identifier: Apache-2.0

package bucketclaim

import (
	"context"
	"fmt"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	kubefake "k8s.io/client-go/kubernetes/fake"
	clienttesting "k8s.io/client-go/testing"
	"k8s.io/client-go/tools/record"
	cosifake "sigs.k8s.io/container-object-storage-interface/client/clientset/versioned/fake"
	"sigs.k8s.io/container-object-storage-interface/controller/pkg/util"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

func TestClaimRetriesKeepIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, subresource string
		ready             bool
	}{
		{"status conflicts", "status", false},
		{"finalizer conflicts", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			stale := bucketClaim1.DeepCopy()
			current := stale.DeepCopy()
			current.Status.BucketReady = tc.ready
			client := cosifake.NewSimpleClientset(goldClass.DeepCopy(), current)
			attempts := 0
			client.PrependReactor("update", "bucketclaims", func(a clienttesting.Action) (bool, runtime.Object, error) {
				if a.GetSubresource() != tc.subresource {
					return false, nil, nil
				}
				attempts++
				if attempts <= 2 {
					return true, nil, apierrors.NewConflict(schema.GroupResource{Group: "objectstorage.k8s.io", Resource: "bucketclaims"}, stale.Name, fmt.Errorf("concurrent update"))
				}
				return false, nil, nil
			})
			listener := NewBucketClaimListener()
			listener.InitializeBucketClient(client)
			listener.InitializeKubeClient(kubefake.NewSimpleClientset())
			listener.InitializeEventRecorder(record.NewFakeRecorder(20))
			if err := listener.Add(ctx, stale); err != nil {
				t.Fatalf("reconcile after conflicts: %v", err)
			}
			if attempts != 3 {
				t.Fatalf("expected two conflicts then success, got %d attempts", attempts)
			}
			got, err := client.ObjectstorageV1alpha1().BucketClaims(stale.Namespace).Get(ctx, stale.Name, metav1.GetOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if got.Status.BucketName != "bucket-"+string(stale.UID) {
				t.Fatalf("lost bucket identity: %q", got.Status.BucketName)
			}
			if got.Status.BucketReady != tc.ready {
				t.Fatalf("readiness changed from %v to %v", tc.ready, got.Status.BucketReady)
			}
			if !controllerutil.ContainsFinalizer(got, util.BucketClaimFinalizer) {
				t.Fatal("missing cleanup finalizer")
			}
		})
	}
}
