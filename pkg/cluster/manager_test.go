package cluster

import (
	"os"
	"path/filepath"
	"testing"

	pb "go.etcd.io/etcd/api/v3/etcdserverpb"
)

func TestExplicitClusterState(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "etcd")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n[ \"$ETCD_INITIAL_CLUSTER_STATE:$ETCD_INITIAL_CLUSTER\" = \"$EXPECTED\" ]\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ETCD_INITIAL_CLUSTER", "stale")
	t.Setenv("ETCD_INITIAL_CLUSTER_STATE", "existing")
	t.Setenv("EXPECTED", "new:etcd-0=https://10.0.0.1:2480")
	m := NewManager(&Config{PodName: "etcd-0", PeerPort: "2480", DataDir: dir})
	cmd, err := m.InitializeNewCluster([]string{"10.0.0.1"}, bin)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}

	// MemberAdd succeeded, but the process stopped before writing the WAL.
	if err := os.Mkdir(filepath.Join(dir, "member"), 0700); err != nil {
		t.Fatal(err)
	}
	m.cfg.PodName = "etcd-2"
	members := []*pb.Member{
		{ID: 1, Name: "etcd-0", PeerURLs: []string{"https://10.0.0.1:2480"}},
		{ID: 2, PeerURLs: []string{"https://10.0.0.3:2480"}},
	}
	t.Setenv("ETCD_INITIAL_CLUSTER_STATE", "new")
	t.Setenv("EXPECTED", "existing:etcd-0=https://10.0.0.1:2480,etcd-2=https://10.0.0.3:2480")
	cmd, err = m.handleMemberJoin(t.Context(), nil, members, nil, []string{"10.0.0.3"}, bin)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("interrupted join: %v", err)
	}
}
