package api

import (
	"testing"

	ct "github.com/sihuangtech/probelune-contracts"
	"github.com/sihuangtech/probelune-dashboard/server/internal/model"
)

func TestStoppedTargetsCloseTheirIncidents(t *testing.T) {
	for _, tc := range []struct {
		name            string
		monitor         ct.Monitor
		node            model.Node
		monitorIncident bool
		closed          bool
	}{
		{"archived monitor", ct.Monitor{Enabled: true, Archived: true}, model.Node{Enabled: true}, true, true},
		{"paused monitor", ct.Monitor{}, model.Node{Enabled: true}, true, true},
		{"active monitor without results", ct.Monitor{Enabled: true}, model.Node{Enabled: true}, true, false},
		{"disabled node", ct.Monitor{Enabled: true}, model.Node{}, false, true},
		{"revoked node", ct.Monitor{Enabled: true}, model.Node{Enabled: true, Revoked: true}, false, true},
		{"offline node", ct.Monitor{Enabled: true}, model.Node{Enabled: true}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testServer(t)
			tc.monitor.ID, tc.monitor.NodeIDs, tc.monitor.MinFailedNodes = "m", []string{"n"}, 1
			tc.monitor.ChannelIDs = []string{"c"}
			tc.node.ID, tc.node.LastSeen = "n", Now()-600
			incident := model.Incident{ID: "i", OpenedAt: Now() - 300, Affected: []string{"n"}}
			if tc.monitorIncident {
				incident.MonitorID = "m"
				tc.node.LastSeen = Now()
			} else {
				incident.NodeID = "n"
			}
			put(t, s, "monitor", "m", tc.monitor)
			put(t, s, "node", "n", tc.node)
			put(t, s, "channel", "c", model.Channel{ID: "c", Enabled: true})
			put(t, s, "incident", "i", incident)

			s.reconcile()
			s.reconcile()

			var got model.Incident
			if err := s.Store.Get("incident", "i", &got); err != nil {
				t.Fatal(err)
			}
			if (got.RecoveredAt != 0) != tc.closed {
				t.Fatalf("recovered_at = %d, want closed %v", got.RecoveredAt, tc.closed)
			}
			closedEvents := 0
			for _, e := range got.Events {
				if e.Kind == "closed" {
					closedEvents++
				}
			}
			if tc.closed && closedEvents != 1 || !tc.closed && closedEvents != 0 {
				t.Fatalf("closed events = %d", closedEvents)
			}
			if n := len(all[model.Incident](s, "incident")); n != 1 {
				t.Fatalf("incidents = %d, want 1", n)
			}
			for _, d := range all[model.Delivery](s, "delivery") {
				t.Fatalf("unexpected notification %q", d.Kind)
			}
		})
	}
}

func TestReopenedMonitorCreatesNewIncident(t *testing.T) {
	s := testServer(t)
	m := ct.Monitor{ID: "m", NodeIDs: []string{"n"}, MinFailedNodes: 1, Interval: 60, Enabled: true, Archived: true, Version: 1}
	put(t, s, "node", "n", model.Node{ID: "n", Enabled: true, LastSeen: Now()})
	put(t, s, "monitor", "m", m)
	put(t, s, "state", "m:n", model.State{ID: "m:n", MonitorID: "m", NodeID: "n", Status: "failed", LastAt: Now(), Version: 1})
	put(t, s, "incident", "i", model.Incident{ID: "i", MonitorID: "m", OpenedAt: Now() - 300, Affected: []string{"n"}})
	s.reconcile()
	m.Archived = false
	put(t, s, "monitor", "m", m)
	s.reconcile()
	open := 0
	for _, v := range all[model.Incident](s, "incident") {
		if v.RecoveredAt == 0 {
			open++
			if v.ID == "i" {
				t.Fatal("closed incident was reopened")
			}
		}
	}
	if open != 1 {
		t.Fatalf("open incidents = %d, want 1", open)
	}
}
