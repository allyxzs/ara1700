package main

import (
	"math"
	"strings"
	"testing"
)

func TestParseFormation(t *testing.T) {
	lines, err := ParseFormation("4-2-3-1")
	if err != nil || len(lines) != 4 || lines[0] != 4 || lines[3] != 1 {
		t.Fatalf("4-2-3-1: %v %v", lines, err)
	}
	for _, bad := range []string{"4-3-2", "4-3", "a-b-c", "7-2-1", ""} {
		if _, err := ParseFormation(bad); err == nil {
			t.Errorf("formation %q should fail", bad)
		}
	}
}

func TestDemoReading(t *testing.T) {
	r, err := Analyze(DemoMatch())
	if err != nil {
		t.Fatal(err)
	}
	if r.State != "home_leading" || r.Phase != "late" || r.MomentumLeader != "away" {
		t.Fatalf("state/phase/momentum: %s %s %s", r.State, r.Phase, r.MomentumLeader)
	}
	if sum := r.ProbHome + r.ProbDraw + r.ProbAway; math.Abs(sum-100) > 0.1 {
		t.Fatalf("probabilities sum %.2f", sum)
	}
	if sum := r.NextGoalHome + r.NextGoalAway + r.NextGoalNone; math.Abs(sum-100) > 0.1 {
		t.Fatalf("next-goal sum %.2f", sum)
	}
	if r.ProbHome <= r.ProbAway {
		t.Fatalf("leading home side should be favourite: %.1f vs %.1f", r.ProbHome, r.ProbAway)
	}
	// Verde attack left (41) into Azul conceded right... mirrored: Verde left vs
	// Azul right is weak; Verde right (29) vs Azul conceded left (44) is the edge.
	if r.Home.BestChannel != "right" {
		t.Fatalf("home best channel = %s, want right", r.Home.BestChannel)
	}
	if r.Away.Momentum <= r.Home.Momentum {
		t.Fatalf("away momentum %.0f should lead home %.0f", r.Away.Momentum, r.Home.Momentum)
	}
	if len(r.Recommendations) == 0 || len(r.Recommendations) > 6 {
		t.Fatalf("recommendations: %d", len(r.Recommendations))
	}
	for i := 1; i < len(r.Recommendations); i++ {
		if r.Recommendations[i].Priority > r.Recommendations[i-1].Priority {
			t.Fatal("recommendations not sorted by priority")
		}
	}
}

func TestLateLeadIsSafeAndChaseAdvice(t *testing.T) {
	m := DemoMatch()
	m.Minute = 88
	r, err := Analyze(m)
	if err != nil {
		t.Fatal(err)
	}
	if r.ProbHome < 85 {
		t.Fatalf("2-1 at 88' should be >85%% home, got %.1f", r.ProbHome)
	}
	codes := map[string]bool{}
	for _, rec := range r.Recommendations {
		codes[rec.Code+"/"+rec.Side] = true
	}
	if !codes["protect_lead/home"] || !codes["chase_game/away"] {
		t.Fatalf("want protect_lead/home and chase_game/away, got %v", codes)
	}
}

func TestLevelLateDecideRisk(t *testing.T) {
	m := DemoMatch()
	m.Minute, m.Away.Goals = 84, 2
	r, err := Analyze(m)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, rec := range r.Recommendations {
		if rec.Code == "decide_risk" {
			found = true
		}
	}
	if !found {
		t.Fatalf("level at 84' should advise decide_risk: %+v", r.Recommendations)
	}
}

func TestKickoffIsBalanced(t *testing.T) {
	m := DemoMatch()
	m.Minute = 0
	m.Home.Goals, m.Away.Goals = 0, 0
	m.Home.XG, m.Away.XG = 0, 0
	m.Home.Shots, m.Away.Shots = 0, 0
	m.Home.OnTarget, m.Away.OnTarget = 0, 0
	m.Home.Last15XG, m.Away.Last15XG = 0, 0
	m.Home.Last15Shots, m.Away.Last15Shots = 0, 0
	m.Home.Fatigue, m.Away.Fatigue = 0, 0
	r, err := Analyze(m)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.ProbHome-r.ProbAway) > 1 || r.MomentumLeader != "balanced" {
		t.Fatalf("kickoff should be balanced: %.1f/%.1f/%.1f %s", r.ProbHome, r.ProbDraw, r.ProbAway, r.MomentumLeader)
	}
}

func TestValidation(t *testing.T) {
	cases := []func(*Match){
		func(m *Match) { m.Minute = 121 },
		func(m *Match) { m.Home.Formation = "4-4-4" },
		func(m *Match) { m.Away.OnTarget = m.Away.Shots + 1 },
		func(m *Match) { m.Home.Possession = 140 },
		func(m *Match) { m.Home.AttackLeft = 90 }, // channel shares explode
		func(m *Match) { m.Away.Name = " " },
		func(m *Match) { m.Home.XG = -1 },
	}
	for i, mutate := range cases {
		m := DemoMatch()
		mutate(&m)
		if _, err := Analyze(m); err == nil {
			t.Errorf("case %d should fail validation", i)
		}
	}
}

func TestShotQualityAndFinishing(t *testing.T) {
	r, _ := Analyze(DemoMatch())
	if math.Abs(r.Home.ShotQuality-1.84/12) > 0.01 {
		t.Fatalf("shot quality %.2f", r.Home.ShotQuality)
	}
	if math.Abs(r.Home.Finishing-0.16) > 0.01 {
		t.Fatalf("finishing %.2f", r.Home.Finishing)
	}
	if r.Home.Midfielders != 3 || r.Away.Midfielders != 5 {
		t.Fatalf("midfielders home %d away %d", r.Home.Midfielders, r.Away.Midfielders)
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoMatch()), ChartSVG(DemoMatch())
	if a != b || !strings.Contains(a, "ARA 1700") || !strings.Contains(a, "#4ade80") {
		t.Fatal("chart not deterministic or missing identity")
	}
}
