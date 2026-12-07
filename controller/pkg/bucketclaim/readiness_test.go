// Copyright 2026 Codemowers OÜ
// SPDX-License-Identifier: Apache-2.0

package bucketclaim

import (
	"context"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubefake "k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/tools/record"
	cosifake "sigs.k8s.io/container-object-storage-interface/client/clientset/versioned/fake"
)

func TestConcurrentBucketReadyIsPreserved(t *testing.T) {
	ctx := context.Background()
	stale := bucketClaim1.DeepCopy()
	current := stale.DeepCopy()
	current.Status.BucketReady = true
	client := cosifake.NewSimpleClientset(goldClass.DeepCopy(), current)
	listener := NewBucketClaimListener()
	listener.InitializeBucketClient(client)
	listener.InitializeKubeClient(kubefake.NewSimpleClientset())
	listener.InitializeEventRecorder(record.NewFakeRecorder(20))
	if err := listener.Add(ctx, stale); err != nil {
		t.Fatalf("reconcile stale claim: %v", err)
	}
	got, err := client.ObjectstorageV1alpha1().BucketClaims(stale.Namespace).Get(ctx, stale.Name, metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Status.BucketReady {
		t.Fatal("stale reconciliation cleared concurrent bucket readiness")
	}
}
