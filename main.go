package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var recText = map[string]map[string]string{
	"en": {
		"protect_lead":       "Protect the lead: compact block, defend the box, counter into space",
		"manage_clock":       "Manage the clock: keep the ball, slow restarts, no risks in build-up",
		"chase_game":         "Chase the game: extra forward, full-backs high, load the box",
		"raise_tempo":        "Raise the tempo: two goals down needs verticality now",
		"ride_momentum":      "Momentum is yours: press the next five minutes hard",
		"stem_momentum":      "Stem their momentum: slow the game, tactical fouls, keep possession",
		"attack_channel":     "Attack the weak channel",
		"fresh_legs":         "Fresh legs: fatigue is high, substitute the wide players first",
		"pressing_fade":      "Pressing will fade: pick triggers instead of chasing everything",
		"shot_selection":     "Shot selection: many low-quality attempts, work the ball closer",
		"finishing_variance": "Creating enough: finishing is below xG, goals should come",
		"discipline_risk":    "Discipline risk: three-plus yellows, avoid duels on a booking",
		"set_pieces":         "Set pieces are a route back: corners are piling up",
		"midfield_overload":  "Midfield overload: use the extra man between the lines",
		"slow_tempo":         "Slow the tempo: leading without control, keep the ball to breathe",
		"decide_risk":        "Level late on: decide how much risk a winner is worth",
		"hold_shape":         "Hold the shape: nothing in the numbers demands a change yet",
	},
	"pt": {
		"protect_lead":       "Proteja a vantagem: bloco compacto, defenda a área, contra-ataque no espaço",
		"manage_clock":       "Gerencie o relógio: segure a bola, retarde reposições, sem risco na saída",
		"chase_game":         "Corra atrás: atacante extra, laterais altos, lote a área",
		"raise_tempo":        "Acelere o ritmo: dois gols atrás pede verticalidade já",
		"ride_momentum":      "O momentum é seu: pressione forte os próximos cinco minutos",
		"stem_momentum":      "Freie o momentum deles: baixe o ritmo, faltas táticas, posse de bola",
		"attack_channel":     "Ataque o canal fraco",
		"fresh_legs":         "Pernas frescas: fadiga alta, substitua primeiro os pontas",
		"pressing_fade":      "A pressão vai cair: escolha gatilhos em vez de perseguir tudo",
		"shot_selection":     "Seleção de chute: muitas tentativas ruins, trabalhe a bola mais perto",
		"finishing_variance": "Criando o suficiente: finalização abaixo do xG, os gols vêm",
		"discipline_risk":    "Risco disciplinar: três ou mais amarelos, evite duelos de quem já tem cartão",
		"set_pieces":         "Bola parada é caminho de volta: os escanteios estão acumulando",
		"midfield_overload":  "Superioridade no meio: use o homem extra entre as linhas",
		"slow_tempo":         "Baixe o ritmo: vencendo sem controle, segure a bola para respirar",
		"decide_risk":        "Empate no fim: decida quanto risco vale o gol da vitória",
		"hold_shape":         "Mantenha a forma: nada nos números pede mudança ainda",
	},
	"es": {
		"protect_lead":       "Protege la ventaja: bloque compacto, defiende el área, contraataca al espacio",
		"manage_clock":       "Gestiona el reloj: guarda el balón, retrasa reanudaciones, sin riesgos en la salida",
		"chase_game":         "A remontar: delantero extra, laterales altos, carga el área",
		"raise_tempo":        "Sube el ritmo: dos goles abajo exige verticalidad ya",
		"ride_momentum":      "El momentum es tuyo: presiona fuerte los próximos cinco minutos",
		"stem_momentum":      "Frena su momentum: baja el ritmo, faltas tácticas, posesión",
		"attack_channel":     "Ataca el canal débil",
		"fresh_legs":         "Piernas frescas: fatiga alta, sustituye primero a los extremos",
		"pressing_fade":      "La presión caerá: elige disparadores en vez de perseguir todo",
		"shot_selection":     "Selección de tiro: muchos intentos malos, acerca el balón",
		"finishing_variance": "Creando lo suficiente: definición bajo el xG, los goles llegarán",
		"discipline_risk":    "Riesgo disciplinario: tres o más amarillas, evita duelos con amonestados",
		"set_pieces":         "El balón parado es camino de vuelta: los córners se acumulan",
		"midfield_overload":  "Superioridad en el medio: usa el hombre extra entre líneas",
		"slow_tempo":         "Baja el ritmo: ganando sin control, guarda el balón para respirar",
		"decide_risk":        "Empate al final: decide cuánto riesgo vale el gol del triunfo",
		"hold_shape":         "Mantén la forma: nada en los números pide un cambio todavía",
	},
}

var channelText = map[string]map[string]string{
	"en": {"left": "left", "center": "center", "right": "right"},
	"pt": {"left": "esquerda", "center": "centro", "right": "direita"},
	"es": {"left": "izquierda", "center": "centro", "right": "derecha"},
}

func printReport(r Report, lang string) {
	titles := map[string]string{
		"en": "ARA 1700 — Football Strategist (demo, 2026-12-18)",
		"pt": "ARA 1700 — Estrategista · Futebol (demo, 2026-12-18)",
		"es": "ARA 1700 — Estratega · Fútbol (demo, 2026-12-18)",
	}
	fmt.Println(titles[lang])
	fmt.Printf("%s %d-%d %s · minute %d · %s · momentum: %s\n",
		r.Home.Name, r.Home.Goals, r.Away.Goals, r.Away.Name, r.Minute, r.Phase, r.MomentumLeader)
	for _, t := range []TeamReport{r.Home, r.Away} {
		fmt.Printf("- %-9s %s  xG %.2f  shotQ %.2f  finishing %+.2f  control %.0f  threat %.0f  momentum %.0f  weak channel: %s (edge %.0f)\n",
			t.Name, t.Formation, t.XG, t.ShotQuality, t.Finishing, t.Control, t.Threat, t.Momentum,
			channelText[lang][t.BestChannel], t.ChannelEdge)
	}
	fmt.Printf("win %.1f%% · draw %.1f%% · away %.1f%% | next goal: home %.1f%% away %.1f%% none %.1f%%\n",
		r.ProbHome, r.ProbDraw, r.ProbAway, r.NextGoalHome, r.NextGoalAway, r.NextGoalNone)
	for _, rec := range r.Recommendations {
		who := map[string]string{"home": r.Home.Name, "away": r.Away.Name, "both": "both"}[rec.Side]
		detail := ""
		if rec.Detail != "" {
			detail = " (" + channelText[lang][rec.Detail] + ")"
		}
		fmt.Printf("  [%d] %s: %s%s\n", rec.Priority, who, recText[lang][rec.Code], detail)
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1700 1.0.0")
	case "demo":
		r, err := Analyze(DemoMatch())
		if err != nil {
			fail(err)
		}
		printReport(r, lang)
	case "analyze", "analisar", "analizar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1700 analyze exemplo/partida.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var m Match
		if err := json.Unmarshal(raw, &m); err != nil {
			fail(err)
		}
		r, err := Analyze(m)
		if err != nil {
			fail(err)
		}
		printReport(r, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoMatch())), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
