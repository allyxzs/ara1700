package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Team is one side of a match snapshot: everything a coach or a fan can read
// off a stats sheet at a given minute. Shares are percentages (0-100).
type Team struct {
	Name         string  `json:"name"`
	Formation    string  `json:"formation"` // e.g. "4-3-3", outfield lines summing to 10
	Goals        int     `json:"goals"`
	XG           float64 `json:"xg"` // expected goals created so far
	Shots        int     `json:"shots"`
	OnTarget     int     `json:"shots_on_target"`
	Possession   float64 `json:"possession"`    // % of the ball
	Passes       int     `json:"passes"`        //
	PassAccuracy float64 `json:"pass_accuracy"` // %
	Pressing     float64 `json:"pressing"`      // 0-100 intensity index
	FieldTilt    float64 `json:"field_tilt"`    // % of final-third touches
	Corners      int     `json:"corners"`
	Fouls        int     `json:"fouls"`
	YellowCards  int     `json:"yellow_cards"`
	Fatigue      float64 `json:"fatigue"` // 0-100, higher = more tired legs
	Last15XG     float64 `json:"last15_xg"`
	Last15Shots  int     `json:"last15_shots"`
	// Attack shares by channel (attacker's left/center/right), summing to ~100.
	AttackLeft   float64 `json:"attack_left"`
	AttackCenter float64 `json:"attack_center"`
	AttackRight  float64 `json:"attack_right"`
	// Shares of xG conceded by defensive channel (this team's left/center/right).
	ConcededLeft   float64 `json:"conceded_left"`
	ConcededCenter float64 `json:"conceded_center"`
	ConcededRight  float64 `json:"conceded_right"`
}

// Match is the full snapshot fed to the strategist.
type Match struct {
	Minute int  `json:"minute"`
	Home   Team `json:"home"`
	Away   Team `json:"away"`
}

// TeamReport is the tactical reading of one side.
type TeamReport struct {
	Name         string  `json:"name"`
	Formation    string  `json:"formation"`
	Lines        []int   `json:"lines"`
	Defenders    int     `json:"defenders"`
	Midfielders  int     `json:"midfielders"`
	Forwards     int     `json:"forwards"`
	Goals        int     `json:"goals"`
	XG           float64 `json:"xg"`
	ShotQuality  float64 `json:"shot_quality"` // xG per shot
	Finishing    float64 `json:"finishing"`    // goals - xG
	Control      float64 `json:"control"`      // 0-100
	Threat       float64 `json:"threat"`       // 0-100
	Momentum     float64 `json:"momentum"`     // 0-100 share of the last 15 minutes
	Pressing     float64 `json:"pressing"`
	Fatigue      float64 `json:"fatigue"`
	BestChannel  string  `json:"best_channel"` // left|center|right, attacker's view
	ChannelEdge  float64 `json:"channel_edge"` // 0-100 matchup edge on that channel
	ExpectedRest float64 `json:"expected_rest_goals"`
}

// Recommendation is a coded tactical suggestion; the UI translates the code.
type Recommendation struct {
	Code     string `json:"code"`
	Side     string `json:"side"` // home|away|both
	Priority int    `json:"priority"`
	Detail   string `json:"detail,omitempty"` // e.g. channel name
}

// Report is the full game reading.
type Report struct {
	Minute          int              `json:"minute"`
	Phase           string           `json:"phase"` // early|middle|late|final_stretch
	State           string           `json:"state"` // level|home_leading|away_leading
	Home            TeamReport       `json:"home"`
	Away            TeamReport       `json:"away"`
	ProbHome        float64          `json:"prob_home"` // % final result
	ProbDraw        float64          `json:"prob_draw"`
	ProbAway        float64          `json:"prob_away"`
	NextGoalHome    float64          `json:"next_goal_home"` // %
	NextGoalAway    float64          `json:"next_goal_away"`
	NextGoalNone    float64          `json:"next_goal_none"`
	MomentumLeader  string           `json:"momentum_leader"` // home|away|balanced
	Recommendations []Recommendation `json:"recommendations"`
	Match           Match            `json:"match"`
}

// ParseFormation splits "4-2-3-1" into lines; outfield players must sum to 10.
func ParseFormation(f string) ([]int, error) {
	parts := strings.Split(strings.TrimSpace(f), "-")
	if len(parts) < 3 || len(parts) > 5 {
		return nil, fmt.Errorf("formation %q: want 3-5 lines like 4-3-3", f)
	}
	lines := make([]int, 0, len(parts))
	sum := 0
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 1 || n > 6 {
			return nil, fmt.Errorf("formation %q: line %q is not 1-6", f, p)
		}
		lines = append(lines, n)
		sum += n
	}
	if sum != 10 {
		return nil, fmt.Errorf("formation %q: outfield lines sum to %d, want 10", f, sum)
	}
	return lines, nil
}

func clamp(v, lo, hi float64) float64 { return math.Min(hi, math.Max(lo, v)) }
func round2(v float64) float64        { return math.Round(v*100) / 100 }

func validateTeam(side string, t Team) error {
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("%s: name is required", side)
	}
	if _, err := ParseFormation(t.Formation); err != nil {
		return fmt.Errorf("%s: %w", side, err)
	}
	if t.Goals < 0 || t.Shots < 0 || t.OnTarget < 0 || t.Passes < 0 || t.Corners < 0 || t.Fouls < 0 || t.YellowCards < 0 || t.Last15Shots < 0 {
		return fmt.Errorf("%s: counts cannot be negative", side)
	}
	if t.OnTarget > t.Shots {
		return fmt.Errorf("%s: shots_on_target (%d) exceeds shots (%d)", side, t.OnTarget, t.Shots)
	}
	if t.XG < 0 || t.Last15XG < 0 {
		return fmt.Errorf("%s: xg cannot be negative", side)
	}
	for name, v := range map[string]float64{
		"possession": t.Possession, "pass_accuracy": t.PassAccuracy, "pressing": t.Pressing,
		"field_tilt": t.FieldTilt, "fatigue": t.Fatigue,
		"attack_left": t.AttackLeft, "attack_center": t.AttackCenter, "attack_right": t.AttackRight,
		"conceded_left": t.ConcededLeft, "conceded_center": t.ConcededCenter, "conceded_right": t.ConcededRight,
	} {
		if v < 0 || v > 100 {
			return fmt.Errorf("%s: %s must be 0-100, got %.1f", side, name, v)
		}
	}
	if s := t.AttackLeft + t.AttackCenter + t.AttackRight; s < 90 || s > 110 {
		return fmt.Errorf("%s: attack channel shares sum to %.0f, want ~100", side, s)
	}
	if s := t.ConcededLeft + t.ConcededCenter + t.ConcededRight; s < 90 || s > 110 {
		return fmt.Errorf("%s: conceded channel shares sum to %.0f, want ~100", side, s)
	}
	return nil
}

func phaseOf(minute int) string {
	switch {
	case minute < 30:
		return "early"
	case minute < 60:
		return "middle"
	case minute < 75:
		return "late"
	default:
		return "final_stretch"
	}
}

// bestChannel mirrors the attacker's channels against the opponent's defensive
// channels (my left attacks your right) and returns the strongest matchup.
func bestChannel(atk, def Team) (string, float64) {
	pairs := []struct {
		name string
		edge float64
	}{
		{"left", math.Sqrt(atk.AttackLeft * def.ConcededRight)},
		{"center", math.Sqrt(atk.AttackCenter * def.ConcededCenter)},
		{"right", math.Sqrt(atk.AttackRight * def.ConcededLeft)},
	}
	best := pairs[0]
	for _, p := range pairs[1:] {
		if p.edge > best.edge {
			best = p
		}
	}
	return best.name, round2(best.edge)
}

func teamReport(t, opp Team, minute int, momentum float64) TeamReport {
	lines, _ := ParseFormation(t.Formation)
	mids := 0
	for _, n := range lines[1 : len(lines)-1] {
		mids += n
	}
	played := math.Max(float64(minute), 20) // avoid noisy per-90 rates early on
	xg90 := t.XG / played * 90
	shots90 := float64(t.Shots) / played * 90
	quality := 0.0
	if t.Shots > 0 {
		quality = t.XG / float64(t.Shots)
	}
	channel, edge := bestChannel(t, opp)
	return TeamReport{
		Name: t.Name, Formation: t.Formation, Lines: lines,
		Defenders: lines[0], Midfielders: mids, Forwards: lines[len(lines)-1],
		Goals: t.Goals, XG: round2(t.XG),
		ShotQuality: round2(quality), Finishing: round2(float64(t.Goals) - t.XG),
		Control:  round2(clamp(0.5*t.Possession+0.3*t.FieldTilt+0.2*t.PassAccuracy, 0, 100)),
		Threat:   round2(clamp(0.7*(xg90/3.2*100)+0.3*(shots90/18*100), 0, 100)),
		Momentum: round2(momentum), Pressing: t.Pressing, Fatigue: t.Fatigue,
		BestChannel: channel, ChannelEdge: edge,
	}
}

// expectedRemaining blends a league-average scoring rate (1.35 goals/90) with
// the rate this team has actually created chances at, adjusted for game state:
// a trailing side pushes (+12%), a leading side protects (-8%), tired legs fade.
func expectedRemaining(t Team, minute, goalDiff int) float64 {
	remaining := clamp(95-float64(minute), 0, 95) // 90 + typical stoppage
	if remaining == 0 {
		return 0
	}
	base := 1.35 / 90
	observed := t.XG / math.Max(float64(minute), 20)
	rate := 0.5*base + 0.5*observed
	switch {
	case goalDiff < 0:
		rate *= 1.12
	case goalDiff > 0:
		rate *= 0.92
	}
	if t.Fatigue >= 70 {
		rate *= 0.95
	}
	return round2(rate * remaining)
}

func poissonPMF(lambda float64, max int) []float64 {
	pmf := make([]float64, max+1)
	if lambda <= 0 {
		pmf[0] = 1
		return pmf
	}
	pmf[0] = math.Exp(-lambda)
	for k := 1; k <= max; k++ {
		pmf[k] = pmf[k-1] * lambda / float64(k)
	}
	return pmf
}

// resultProbabilities convolves both Poisson distributions over the remaining
// goals and folds in the current score.
func resultProbabilities(diff int, lambdaHome, lambdaAway float64) (home, draw, away float64) {
	ph, pa := poissonPMF(lambdaHome, 10), poissonPMF(lambdaAway, 10)
	for i, p := range ph {
		for j, q := range pa {
			switch final := diff + i - j; {
			case final > 0:
				home += p * q
			case final < 0:
				away += p * q
			default:
				draw += p * q
			}
		}
	}
	total := home + draw + away
	return round2(home / total * 100), round2(draw / total * 100), round2(away / total * 100)
}

func recommendations(m Match, home, away TeamReport) []Recommendation {
	var recs []Recommendation
	add := func(code, side string, prio int, detail string) {
		recs = append(recs, Recommendation{Code: code, Side: side, Priority: prio, Detail: detail})
	}
	sides := []struct {
		side string
		t    Team
		r    TeamReport
		opp  TeamReport
		diff int
	}{
		{"home", m.Home, home, away, m.Home.Goals - m.Away.Goals},
		{"away", m.Away, away, home, m.Away.Goals - m.Home.Goals},
	}
	for _, s := range sides {
		switch {
		case m.Minute >= 75 && s.diff == 1:
			add("protect_lead", s.side, 90, "")
		case m.Minute >= 75 && s.diff >= 2:
			add("manage_clock", s.side, 80, "")
		case m.Minute >= 70 && s.diff < 0:
			add("chase_game", s.side, 92, "")
		case s.diff <= -2:
			add("raise_tempo", s.side, 74, "")
		}
		if s.r.Momentum >= 65 {
			add("ride_momentum", s.side, 70, "")
		}
		if s.opp.Momentum >= 65 && s.diff >= 0 {
			add("stem_momentum", s.side, 76, "")
		}
		if s.r.ChannelEdge >= 36 {
			add("attack_channel", s.side, 66, s.r.BestChannel)
		}
		if s.t.Fatigue >= 72 {
			add("fresh_legs", s.side, 68, "")
		}
		if s.t.Pressing >= 75 && m.Minute >= 60 {
			add("pressing_fade", s.side, 60, "")
		}
		if s.t.Shots >= 8 && s.r.ShotQuality < 0.08 {
			add("shot_selection", s.side, 62, "")
		}
		if s.r.Finishing <= -0.8 {
			add("finishing_variance", s.side, 55, "")
		}
		if s.t.YellowCards >= 3 {
			add("discipline_risk", s.side, 58, "")
		}
		if s.t.Corners >= 7 && s.diff <= 0 {
			add("set_pieces", s.side, 57, "")
		}
		if s.r.Midfielders-s.opp.Midfielders >= 2 {
			add("midfield_overload", s.side, 56, "")
		}
		if s.diff > 0 && m.Minute >= 60 && s.r.Control < 45 {
			add("slow_tempo", s.side, 64, "")
		}
	}
	if m.Home.Goals == m.Away.Goals && m.Minute >= 80 {
		add("decide_risk", "both", 85, "")
	}
	if len(recs) == 0 {
		add("hold_shape", "both", 50, "")
	}
	sort.SliceStable(recs, func(i, j int) bool { return recs[i].Priority > recs[j].Priority })
	if len(recs) > 6 {
		recs = recs[:6]
	}
	return recs
}

// Analyze reads a match snapshot and returns probabilities, indices and advice.
func Analyze(m Match) (Report, error) {
	if m.Minute < 0 || m.Minute > 120 {
		return Report{}, fmt.Errorf("minute must be 0-120, got %d", m.Minute)
	}
	if err := validateTeam("home", m.Home); err != nil {
		return Report{}, err
	}
	if err := validateTeam("away", m.Away); err != nil {
		return Report{}, err
	}
	// Momentum: share of the last 15 minutes, xG weighted above raw shots.
	momHome := 50.0
	if tot := m.Home.Last15XG + m.Away.Last15XG; tot > 0 {
		momHome = 0.65*(m.Home.Last15XG/tot*100) + 0.35*50
		if shots := m.Home.Last15Shots + m.Away.Last15Shots; shots > 0 {
			momHome = 0.65*(m.Home.Last15XG/tot*100) + 0.35*(float64(m.Home.Last15Shots)/float64(shots)*100)
		}
	} else if shots := m.Home.Last15Shots + m.Away.Last15Shots; shots > 0 {
		momHome = float64(m.Home.Last15Shots) / float64(shots) * 100
	}
	home := teamReport(m.Home, m.Away, m.Minute, momHome)
	away := teamReport(m.Away, m.Home, m.Minute, 100-momHome)
	diff := m.Home.Goals - m.Away.Goals
	home.ExpectedRest = expectedRemaining(m.Home, m.Minute, diff)
	away.ExpectedRest = expectedRemaining(m.Away, m.Minute, -diff)
	ph, pd, pa := resultProbabilities(diff, home.ExpectedRest, away.ExpectedRest)

	// Next goal: competing Poisson processes over the remaining minutes.
	nextHome, nextAway, nextNone := 0.0, 0.0, 100.0
	if tot := home.ExpectedRest + away.ExpectedRest; tot > 0 {
		anyGoal := 1 - math.Exp(-tot)
		nextHome = round2(home.ExpectedRest / tot * anyGoal * 100)
		nextAway = round2(away.ExpectedRest / tot * anyGoal * 100)
		nextNone = round2(math.Exp(-tot) * 100)
	}
	state := "level"
	if diff > 0 {
		state = "home_leading"
	} else if diff < 0 {
		state = "away_leading"
	}
	leader := "balanced"
	if momHome >= 58 {
		leader = "home"
	} else if momHome <= 42 {
		leader = "away"
	}
	return Report{
		Minute: m.Minute, Phase: phaseOf(m.Minute), State: state,
		Home: home, Away: away,
		ProbHome: ph, ProbDraw: pd, ProbAway: pa,
		NextGoalHome: nextHome, NextGoalAway: nextAway, NextGoalNone: nextNone,
		MomentumLeader:  leader,
		Recommendations: recommendations(m, home, away),
		Match:           m,
	}, nil
}

// DemoMatch is a fixed, fictional snapshot (reference date 2026-12-18):
// Verde FC lead Azul EC 2-1 at minute 67, but the visitors own the momentum.
func DemoMatch() Match {
	return Match{
		Minute: 67,
		Home: Team{
			Name: "Verde FC", Formation: "4-3-3", Goals: 2, XG: 1.84, Shots: 12, OnTarget: 6,
			Possession: 56, Passes: 438, PassAccuracy: 85, Pressing: 71, FieldTilt: 58,
			Corners: 5, Fouls: 9, YellowCards: 1, Fatigue: 64,
			Last15XG: 0.18, Last15Shots: 2,
			AttackLeft: 41, AttackCenter: 30, AttackRight: 29,
			ConcededLeft: 30, ConcededCenter: 38, ConcededRight: 32,
		},
		Away: Team{
			Name: "Azul EC", Formation: "4-2-3-1", Goals: 1, XG: 1.21, Shots: 9, OnTarget: 3,
			Possession: 44, Passes: 351, PassAccuracy: 81, Pressing: 78, FieldTilt: 42,
			Corners: 7, Fouls: 12, YellowCards: 3, Fatigue: 73,
			Last15XG: 0.52, Last15Shots: 5,
			AttackLeft: 33, AttackCenter: 36, AttackRight: 31,
			ConcededLeft: 44, ConcededCenter: 31, ConcededRight: 25,
		},
	}
}
