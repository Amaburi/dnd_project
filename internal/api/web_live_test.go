//go:build integration

package api

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestLiveRecovery(t *testing.T) {
	if os.Getenv("ASH_WEB_TEST") != "1" {
		t.Skip("set ASH_WEB_TEST=1 after building web")
	}
	h := newHarness(t, `{"action":"narrative","confidence":"high"}`, "Lonceng bergetar.", `{"action":"skill_check","skill":"stealth","suggested_dc":15,"confidence":"high"}`, "Ombak surut.", `{"action":"talk","target":"Lyra","npc_outcome":"paid_generously","confidence":"high"}`, "Terima kasih, Nara.",
		`{"action":"talk","target":"Lyra","npc_outcome":"threatened","confidence":"high"}`, "Pergi sekarang.",
		`{"action":"talk","target":"Lyra","npc_outcome":"kept_promise","confidence":"high"}`, "Kau menepati janji.", `{"action":"talk","target":"Neris","npc_outcome":"helped","confidence":"high"}`, "Terima kasih dari laut.")
	srv := httptest.NewServer(h.server.router)
	defer srv.Close()
	bridge := exec.Command("node", "bridge.mjs")
	bridge.Dir = os.Getenv("ASH_WEB_DIR")
	if bridge.Dir == "" {
		bridge.Dir = "../../web"
	}
	setup := exec.Command("node", "start-campaign.mjs")
	setup.Dir = bridge.Dir
	setup.Env = []string{"PATH=" + os.Getenv("PATH"), "DND_API_TOKEN=" + testToken, "ASH_PORT=" + strings.Split(srv.URL, ":")[2]}
	log, err := setup.CombinedOutput()
	if err != nil {
		t.Fatalf("campaign setup: %v %s", err, log)
	}
	id := strings.TrimPrefix(strings.Split(string(log), "\n")[0], "ASH_CAMPAIGN=")
	bridge.Env = append(setup.Env, "ASH_CAMPAIGN="+id, "HOME="+t.TempDir())
	if err := bridge.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { bridge.Process.Kill(); bridge.Wait() }()
	time.Sleep(time.Second)
	cmd := exec.Command("python", "probe_live.py")
	cmd.Env = append(os.Environ(), "TEST_ORIGIN="+srv.URL, "TEST_OPERATOR="+testToken)
	out, err := cmd.CombinedOutput()
	t.Log(string(out))
	if err != nil {
		t.Fatal(err)
	}
	if h.stub.CallCount() != 12 {
		t.Fatalf("calls %d", h.stub.CallCount())
	}
}
