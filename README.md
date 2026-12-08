# termanim

Thirty-six terminal animations and a game in Go, on
[tcell](https://github.com/gdamore/tcell). They run in a terminal, and —
because they never create or destroy the screen they are given — equally in a
browser through [tuiwasm](https://github.com/0magnet/tuiwasm) or inside any
program that already owns a `tcell.Screen`.

**Live demo** — every animation here runs in a browser tab as part of
[tuiwasm](https://tuiwasm.magnetosphere.net/), which registers them from this
package. Each has a page of its own:
[matrix](https://tuiwasm.magnetosphere.net/?demo=matrix) ·
[donut](https://tuiwasm.magnetosphere.net/?demo=donut) ·
[fireworks](https://tuiwasm.magnetosphere.net/?demo=fireworks) ·
[aquarium](https://tuiwasm.magnetosphere.net/?demo=aquarium) ·
[boids](https://tuiwasm.magnetosphere.net/?demo=boids) ·
[plasma](https://tuiwasm.magnetosphere.net/?demo=plasma) ·
[starfield](https://tuiwasm.magnetosphere.net/?demo=starfield) ·
[life](https://tuiwasm.magnetosphere.net/?demo=life) — and the rest from the
launcher there.

![The animations](docs/termanim-gallery.png "every animation in the package, one frame each, captured from the browser build")

Each tile above is a real frame, screenshotted from the browser build rather
than drawn for the README — so what a tile shows is what the animation does at
some moment, including the ones that take a while to establish themselves.

```sh
go install github.com/0magnet/termanim@latest

termanim --list   # or: termanim --help
termanim donut
```

Press `q`, `Escape` or `Ctrl-C` to stop.

## What is here

Fields and simulations, drawn on the pixel surface:

| package | effect |
|---|---|
| `fire` | a heat grid seeded with noise and cooled upward |
| `plasma` | summed sine waves of position, offset by time |
| `metaballs` | blobs that bulge and merge as they approach |
| `moire` | two drifting ripples interfering |
| `lavalamp` | wax that heats, rises, cools and sinks in a vessel |
| `tunnel` | flying down a textured tube |
| `starfield` | stars streaming past the viewer |
| `donut` | a lit torus with a z-buffer |
| `cube` | a rotating wireframe solid, shaded by depth |
| `atom` | electrons on tilted orbits round a glowing nucleus |
| `boids` | flocking by separation, alignment and cohesion |
| `rain` | drops with depth, slant, streaks and splashes |
| `snow` | flakes that sway, settle and drift into banks |
| `fireworks` | shells that rise, burst and droop into willows |
| `life` | Conway's life, colored by how long a cell has lived |
| `langton` | Langton's ants: chaos, then the highway |
| `sand` | grains heaping at their angle of repose |
| `maze` | a maze carved by backtracking, then solved |
| `ripple` | a ripple tank: rain falling, rings meeting and interfering |
| `reaction` | Gray–Scott reaction–diffusion: spots that divide into a labyrinth |
| `physarum` | slime mold laying trails and building a transport network |
| `flow` | particles carried through a divergence-free curl-noise field |
| `frost` | a crystal growing by diffusion-limited aggregation |
| `wolfram` | elementary cellular automata scrolling upward — 30, 90, 110 |
| `pendulum` | double pendulums released together, shearing apart |
| `lightning` | a branching discharge: leader, return stroke, afterglow |
| `aurora` | curtains of light, folding, with the creases where they turn |
| `julia` | a Julia set morphing as its parameter walks the cardioid |
| `parrot` | the party parrot, rolling once around the hue wheel |
| `bounce` | the screensaver logo, and the wait for it to hit a corner |
| `magnetosphere` | the logo from magnetosphere.net, its rings and field counter-scrolling |

Made of characters, painting glyphs directly:

| package | effect |
|---|---|
| `matrix` | falling columns of glyphs |
| `aquarium` | fish swimming past swaying seaweed |
| `pipes` | pipes growing and turning, with correct elbows |
| `bonsai` | a bonsai tree growing branch by branch |
| `clock` | an analog clock, after aclock |

A game, played on the keyboard:

| package | game |
|---|---|
| `tetris` | falling blocks on a 10 by 16 board, one move per turn |

`tetris` plays itself until a key is pressed. A D move, Q E rotate, Space
lets the piece fall a row and S drops it; the arrows work too, and Escape
quits (Q is a move here). Each move is followed by a fall of one row, and the
game advances only by moves, so a game is a pure function of its seed and its
moves. `tetris.Play` records them, `tetris.MoveRecordText` writes them as a
move file, and `tetris.ReplayFramesText` replays one as text frames that are
the same byte for byte every time. That is the reference for a port of the game
to CX (skycoin-cx-agents#79).

`canvas` holds the surface, the palettes and the frame loop they share.

## Behind other text

`matrix/backdrop` composes text over the rain instead of replacing the screen
with it. The text keeps a cell of clear either side of every word, so it stays
readable, and the rain fills what the layout left empty. Two shapes use it, and
both are in service.

**A still frame behind a help screen.** `matrix/backdrop/cobrarain` wraps a
cobra command's help function, buffers what it would have printed, and renders
the rain behind it:

```go
cobrarain.On(rootCmd, backdrop.Options{})
```

That is the whole integration. Help for every command under the root goes
through it, because cobra looks up the help function on the parent when a
command has none of its own. `termanim rainhelp` is a worked example — a CLI with
nothing in it but that one call.

It is a *still*: nothing takes over the terminal, nothing waits for a key, and
the help scrolls up the scrollback the way help does. Seed it and the same
frame comes back every time:

```
go run . rainhelp --seed 1 --help     # the same frame every time
go run . rainhelp --help | cat        # plain, as a pipe should be
```

Redirecting or piping turns it off, so `--help | less` and a `--help` pasted
into a bug report are both plain text. Wire it *after* anything else that
styles the help — `coloredcobra`, say — since it captures whichever help
function is installed when it is called.

**It does not have to be the rain.** Set `Options.Anim` and any of the
animations above goes behind the text instead — through `Render`, through the
`Painter`, and through `cobrarain`, which needed no changes to gain it:

```go
cobrarain.On(rootCmd, backdrop.Options{Anim: plasma.New(), Dim: 3})
p := backdrop.New(backdrop.Options{Anim: fire.New(0), Dim: 2, Pad: -1, GapMin: 4})
```

`RenderAnim` and `NewFor` are the same thing with the animation passed
directly, for a caller holding one rather than filling in options. Which suits
it is a question of density: the rain is mostly gaps, which is what makes it
read as something *behind* the text, while a plasma or a fire covers every
cell and puts the text on a solid field. `Dim` and `GapMin` are the knobs for
that, and something sparse — a starfield, fireworks, `frost` — needs neither.
The examples above set `Dim` for that reason: an undimmed plasma is bright
enough across every cell that the help sits on it rather than in front of it.

**An animated background behind a TUI.** `backdrop.New` returns a `Painter`
that keeps the rain's state between frames, so a full-screen program can
redraw its own text over a rain that keeps falling:

```go
p := backdrop.New(backdrop.Options{Pad: -1, GapMin: 4, Force: true})
for {
    io.WriteString(out, p.Frame(render(), dt)) // or p.Tick(render())
}
```

`Frame` advances by elapsed time and `Tick` by one step, which is the same
distinction the animations themselves draw — see **Frame rate** below. The
options above are skywire's, which drives this under `skywire --tui`: `Pad: -1`
and `GapMin: 4` because that program composes its own screen and tells the
backdrop where the empty space is, and `Force: true` because it is undimmed —
the clear cell either side of each word is what keeps the text legible, and
`GapMin` already confines the rain to the gaps.

**Any of the pixel animations, not just the rain.** `RenderAnim` is `Render`
with something else behind the text, and `NewFor` is `New` the same way:

```go
fmt.Print(backdrop.RenderAnim(help, starfield.New(0), backdrop.Options{}))

p := backdrop.NewFor(plasma.New(), backdrop.Options{Pad: -1, GapMin: 4})
```

Anything implementing `canvas.Animation` works, which is thirty-one of the effects
here and anything you write. What made this possible was giving the compositor
a cell type of its own: it used to read `matrix.Cell`, which carries an
`Intensity` into a green ramp and a `Hot` flag for the highlighted leading
glyph — the rain's own vocabulary, asking questions a plasma cannot answer.
`backdrop.Cell` is a glyph and the colors to draw it in, `backdrop.Frame` is a
grid of those, and the two adapters that fill one — `Frame.FromMatrix` and
`Frame.FromSurface` — are where each animation's own model is resolved. Fill a
`Frame` yourself and `RenderFrame` will composite over it.

`FromSurface` is the half-block trick working under text rather than on a
screen of its own: two pixel rows to the cell row, and a cell with one pixel
lit drawn as whichever block leaves the other half to the terminal.

Sparse effects suit this best — `snow`, `rain`, `starfield`, `life`,
`fireworks`, `boids` leave most cells clear, which is what makes a backdrop
read as something *behind*. The dense fields, `plasma` and `metaballs` and
`fire`, cover every cell and put the text on a solid field; `Dim` and `GapMin`
are the knobs for that. `Warm` is the pixel animations' equivalent of `Steps`,
since they open on an empty screen and take a second to fill.

The four `CellAnimation` effects — `aquarium`, `pipes`, `clock`, `bonsai` —
paint a `tcell.Screen` rather than a surface and are still out of reach. They
would need a screen-to-cell adapter, which is a different piece of work.

## Two pixels per cell

A terminal cell is about twice as tall as it is wide, so an animation drawn one
pixel per cell looks squat and coarse. `canvas.Surface` draws every cell as an
upper half block — `▀`, foreground coloring the top half, background the
bottom — which gives two independently colored pixels per cell, roughly
square, at no cost. An animation sees a surface twice the height of the
terminal and never thinks about it.

Not everything wants that. `matrix`, `aquarium`, `pipes`, `bonsai` and `clock` are made
of characters, and squeezing them onto a pixel surface would throw away the
thing they are made of, so they implement `canvas.CellAnimation` and paint
glyphs. Both shapes share the same loop, keys and resize handling.

## ASCII by shape

`termanim --shape cube` draws any pixel animation as plain ASCII instead: the
animation gets a surface of 2x4 pixels per cell, each cell is sampled in six
circles, and the printable character whose own samples are nearest is drawn
in the cell's color. This is Alex Harri's method from
[ASCII characters are not pixels](https://alexharri.com/blog/ascii-rendering);
the matcher and its glyph table, measured from a real bitmap font, come from
[img2txt-go](https://github.com/0magnet/img2txt-go)'s `shape` package, shared
with its `img2txt -s`. Wireframes, mazes and outlines come out as `/ \ | _`
strokes; smooth color fields like plasma lose most of their color, so the half
blocks stay the default. A host turns it on by wrapping its screen in
`canvas.ShapeScreen`; glyph animations ignore it.

## Writing another one

Implement two methods and hand it to `canvas.Run`:

```go
type Animation interface {
	Resize(w, h int)                    // allocate here, not per frame
	Frame(s *canvas.Surface, dt float64) // dt is seconds since the last frame
}
```

`Resize` is called once before the first frame and again on every size change,
so buffers are allocated there and the frame path stays allocation-free — which
matters at sixty frames a second in a browser. Most packages here have a test
asserting `Frame` allocates nothing.

Scale every motion by `dt` and express its constant per second. `canvas` clamps
`dt` to 0.1 s, so a stalled process resumes rather than teleporting everything
across the screen in one step.

## In a browser

`web/` is the same animations running in a websh terminal compiled to WebAssembly. The page opens into a picker and `termanim fire` and the rest work at its prompt. `web/build.sh out` builds the page with TinyGo, and `web/build.sh itch out` also makes a zip for itch.io, which serves it from a nested path, so every path in it is relative and nothing is kept in the browser.

## Frame rate

The default is 60, and it fits: measured on a 200x50 terminal these effects
compute a frame in 0.05 to 4.3 ms, while handing a full screen to tcell costs
about 6.8 ms whatever is being drawn. The output path dominates and is the same
for all of them, so even the heaviest sits inside a 16.7 ms budget.

Every animation advances by **elapsed time**, not by frame. `Frame` is given
the seconds since the last one, and every rate is expressed per second. That
buys two things:

- The target rate can change without changing how fast anything appears to
  move.
- A browser tab that misses ticks drops frames instead of running in slow
  motion, which is what happens when motion is counted per frame.

Most packages have a test asserting it: the same wall-clock interval, divided
into frames two different ways, must reach the same state. Several are
pixel-identical between 30 and 60 fps.

Where the rule is a discrete step — a Life generation, an ant's move, a grain
falling one cell — the animation keeps a time accumulator and runs whole steps
from it, rather than a fractional one. Those are documented as a rate per
second on the type.

Converting this exposed two bugs that had nothing to do with frame rate as
such. A drag written as `v *= 0.9` per frame is not a property of the fluid at
all but of how often it is drawn, and had to become `exp(-rate·dt)`. And a
projectile under gravity does not follow the same arc when stepped at a
different size unless it is integrated with the midpoint form.

## Provenance

Every effect here is written from a description of the technique, not from
anyone's source.

The methods are old and widely documented: a heat grid cooled toward the
average of the cells beneath it; a sum of sine waves of the pixel coordinates
offset by time; an inverse-square field per blob; a torus parametrised by two
angles and depth-tested; Reynolds' three flocking rules; B3/S23; a recursive
backtracker. Matrix rain, an aquarium, pipes and a bonsai are each fully
described by what they look like.

Programs that draw the same things — libcaca's `cacafire` and `cacademo`,
aalib's `aafire`, `TMatrix`, `neo`, `cmatrix`, `asciiquarium`, `cbonsai`,
`pipes.sh` — were used as a reference for *what the result should look like*,
and most of those are GPL. None of their code was read into this, and none of
their artwork is used: the fish here are drawn from scratch and are
deliberately simpler than `asciiquarium`'s. That is why this repository can be
MIT.

## License

MIT — see [LICENSE](LICENSE).

## Dependency Graph

Made with [goda](https://github.com/loov/goda):

```
# GOOS=js: the import edges of a wasm program live in js/wasm-tagged
# files and are invisible to a host-context run
GOOS=js GOARCH=wasm go run github.com/loov/goda@latest graph github.com/0magnet/termanim/... | dot -Tsvg -o docs/termanim-goda-graph.svg
```

![Dependency Graph](docs/termanim-goda-graph.svg "github.com/0magnet/termanim Dependency Graph")

## Lines of Code

Made with [gocloc](https://github.com/hhatto/gocloc) (excludes `vendor/`, `node_modules/`, `.git/`):

```
gocloc --not-match-d='(vendor|node_modules|\.git)' .
```

```
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                             112           2461           7182          19688
Markdown                         1             65              0            263
Makefile                         1             21             52            104
YAML                             1              0              7             98
Bourne Shell                     1              8             17             31
JSON                             1              0              0              8
-------------------------------------------------------------------------------
TOTAL                          117           2555           7258          20192
-------------------------------------------------------------------------------
```
