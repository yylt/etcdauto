package init

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestEtcdEnvironment(t *testing.T) {
	for _, tc := range []struct{ heartbeat, election, metrics, wantHeartbeat, wantElection, wantMetrics string }{
		{"", "", "", "200", "2000", "basic"},
		{"500", "12000", "extensive", "500", "12000", "extensive"},
		{"300", "", "", "300", "2000", "basic"},
	} {
		t.Setenv("ETCD_HEARTBEAT_INTERVAL", tc.heartbeat)
		t.Setenv("ETCD_ELECTION_TIMEOUT", tc.election)
		t.Setenv("ETCD_METRICS", tc.metrics)
		if err := SetupEnvironment(&EnvConfig{}); err != nil {
			t.Fatal(err)
		}
		for key, want := range map[string]string{"ETCD_HEARTBEAT_INTERVAL": tc.wantHeartbeat, "ETCD_ELECTION_TIMEOUT": tc.wantElection, "ETCD_METRICS": tc.wantMetrics} {
			if got := os.Getenv(key); got != want {
				t.Errorf("%s = %q, want %q", key, got, want)
			}
		}
	}
}

func TestLivezScript(t *testing.T) {
	dir := t.TempDir()
	env := filepath.Join(dir, "env")
	script := filepath.Join(dir, "livez.sh")
	cfg := &EnvConfig{PodName: "etcd-0", CertDir: dir, ClientPort: "12379", ClientHTTPPort: "2481"}
	if err := WriteEtcdctlEnvFile(cfg, env); err != nil {
		t.Fatal(err)
	}
	if err := WriteLivezScript(env, script); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "curl"), []byte("#!/bin/bash\necho \"${!#}\"\nexit 22\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	cmd := exec.Command(script)
	out, err := cmd.CombinedOutput()
	if err == nil || cmd.ProcessState.ExitCode() != 22 || string(out) != "https://127.0.0.1:12379/livez\n" {
		t.Fatalf("livez: output %q, error %v", out, err)
	}
}
