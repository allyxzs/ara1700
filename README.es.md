# ARA 1700 — Estratega · Fútbol

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![Demo de ARA 1700](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo de ARA 1700">

> Lectura de juego y estrategia para quien juega y para quien anima.

ARA 1700 convierte una foto del partido — minuto, marcador, formaciones, xG,
tiros, posesión, presión, inclinación del campo, fatiga y canales de ataque —
en una lectura táctica: probabilidades del resultado final (modelo de Poisson
en los minutos restantes), opciones del próximo gol, momentum de los últimos
15 minutos, índices de control/amenaza, el canal débil del rival para atacar y
recomendaciones priorizadas (protege la ventaja, a remontar, piernas frescas,
frena su momentum…). Local y privado: corre solo en `127.0.0.1:17000`, solo
biblioteca estándar, cero dependencias, sin telemetría, nada sale de tu máquina.

## Qué hace

- **Probabilidades de resultado** — los goles esperados restantes mezclan el
  promedio de la liga (1,35/90) con las ocasiones que cada equipo realmente
  creó, ajustadas por el estado del juego (abajo acelera, arriba protege) y la
  fatiga; ambas distribuciones de Poisson se combinan sobre el marcador actual.
- **Momentum** — participación en los últimos 15 minutos, con el xG pesando
  más que los tiros brutos.
- **Índices** — control (posesión, inclinación del campo, precisión de pase),
  amenaza (xG y tiros por 90), calidad de tiro (xG/tiro) y definición
  (goles − xG).
- **Duelo de canales** — tus canales de ataque espejados contra dónde el rival
  concede xG, nombrando el canal débil y su ventaja.
- **Recomendaciones** — 17 reglas codificadas con prioridades, totalmente
  traducidas en la interfaz (EN/PT/ES).
- **Pizarra táctica** — ambas formaciones dibujadas en el campo, con panel
  «¿y si…?»: mueve el minuto, cambia el marcador o una formación y recalcula.

## Demo (datos ficticios, fecha de referencia 2026-12-18)

```text
$ ./bin/ara1700 demo --lang es
ARA 1700 — Estratega · Fútbol (demo, 2026-12-18)
Verde FC 2-1 Azul EC · minute 67 · late · momentum: away
- Verde FC  4-3-3  xG 1.84  shotQ 0.15  finishing +0.16  control 62  threat 81  momentum 27  weak channel: derecha (edge 36)
- Azul EC   4-2-3-1  xG 1.21  shotQ 0.13  finishing -0.21  control 51  threat 56  momentum 73  weak channel: centro (edge 37)
win 74.8% · draw 19.8% · away 5.5% | next goal: home 34.2% away 30.5% none 35.4%
  [76] Verde FC: Frena su momentum: baja el ritmo, faltas tácticas, posesión
  [70] Azul EC: El momentum es tuyo: presiona fuerte los próximos cinco minutos
  [68] Azul EC: Piernas frescas: fatiga alta, sustituye primero a los extremos
  [66] Azul EC: Ataca el canal débil (centro)
  [60] Azul EC: La presión caerá: elige disparadores en vez de perseguir todo
  [58] Azul EC: Riesgo disciplinario: tres o más amarillas, evita duelos con amonestados
```

![Interfaz de ARA 1700](assets/print.png)

![Gráfico de la lectura del partido](assets/grafico.svg)

## Cómo ejecutarlo

Requiere Go 1.22+.

```sh
./bin/ara1700 demo                        # demo determinista sin conexión
./bin/ara1700 demo --lang es              # CLI en español (en|pt|es)
./bin/ara1700 analyze exemplo/partida.json
./bin/ara1700 grafico assets/grafico.svg  # gráfico generado por el propio código
./bin/ara1700 serve                       # http://127.0.0.1:17000
./bin/ara1700 --version
make check                                # vet + pruebas + diff del gráfico + demo + ejemplo
```

La interfaz web es totalmente trilingüe — inglés por defecto, con selector
EN/PT/ES visible y preferencia guardada en `localStorage`.

## API

| Ruta | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1700","porta":17000}` |
| `GET /api/demo` | Lectura completa del partido ficticio de la demo (JSON) |
| `POST /api/analyze` | Foto del partido en JSON (ver `exemplo/partida.json`) → lectura en JSON |

## Pruebas

```sh
make test   # go vet + go test ./... -count=1
```

Las pruebas cubren lectura de formaciones, suma de probabilidades, seguridad
de la ventaja al final, momentum, duelo de canales, validación, la API HTTP y
el contrato trilingüe (mismo conjunto de claves i18n en EN/PT/ES, selector +
preferencia guardada, tres README enlazados).

## Privacidad

Local por diseño: el servidor escucha solo en `127.0.0.1:17000`, sin peticiones
externas, sin CDN, sin cuentas y sin telemetría. Tus datos de partido nunca
salen de la máquina.

## Límites honestos

- Ayuda de lectura, no bola de cristal: el modelo de Poisson usa solo la foto
  que entregas — sin calidad de jugadores, expulsiones a mitad del modelo,
  clima ni datos de casas de apuestas. Las probabilidades son estimaciones,
  nunca garantías.
- **Nunca es consejo de apuestas.** Nada de esto debe usarse para apostar.
- Canales e índices son tan buenos como las estadísticas que alimentes.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
