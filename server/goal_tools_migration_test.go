package server

import (
	"testing"
)

func TestRebindProveGoalDefaultRunsOnce(t *testing.T) {
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		t.Skipf("postgres unavailable (%v) — skipping", err)
	}
	t.Cleanup(func() { m.Close() })
	s := &Server{m: m}
	pg := m.pg
	if _, err := pg.Exec(`UPDATE tools SET agents='[]' WHERE key='prove_goal'`); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.Exec(`DELETE FROM settings WHERE key='prove_goal_rebind_default_v1'`); err != nil {
		t.Fatal(err)
	}
	bound := func() bool {
		t.Helper()
		var ok bool
		if err := pg.QueryRow(`SELECT agents ? 'planner' FROM tools WHERE key='prove_goal'`).Scan(&ok); err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if bound() {
		t.Fatal("test fixture must start with prove_goal unbound")
	}
	s.rebindProveGoalDefault()
	if !bound() {
		t.Fatal("prove_goal was not rebound to planner")
	}
	var flag string
	if err := pg.QueryRow(`SELECT value FROM settings WHERE key='prove_goal_rebind_default_v1'`).Scan(&flag); err != nil || flag != "true" {
		t.Fatalf("migration flag = %q, err=%v", flag, err)
	}

	// A later deliberate UI unbinding must survive subsequent restarts.
	if _, err := pg.Exec(`UPDATE tools SET agents='[]' WHERE key='prove_goal'`); err != nil {
		t.Fatal(err)
	}
	s.rebindProveGoalDefault()
	if bound() {
		t.Fatal("one-time migration undid a later manual unbinding")
	}
}
