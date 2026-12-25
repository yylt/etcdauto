package init

import (
	"os"
	"testing"
)

func TestEtcdEnvironment(t *testing.T) {
	for _, tc := range []struct{ heartbeat, election, metrics, wantHeartbeat, wantElection, wantMetrics string }{
		{"", "", "", "500", "12000", "basic"},
		{"200", "2000", "extensive", "200", "2000", "extensive"},
		{"300", "", "", "300", "12000", "basic"},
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
