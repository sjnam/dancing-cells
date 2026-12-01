# Dancing Cells

[한국어](README.md) | English

This library solves exact covering problems with colors (XCC), not with
dancing links but with Knuth's sparse-set technique, **dancing cells**. It is
the dancing-cells counterpart of [`sjnam/dlx`](https://github.com/sjnam/dlx)
and offers the same library API, so the example programs of dlx carry over
almost unchanged.

The library is a **literate program**. The whole source lives in five
[GWEB](https://github.com/sjnam/gweb) documents, written in Korean:
[`dcells.gw`](dcells.gw), [`ssxcc.gw`](ssxcc.gw), [`ssmcc.gw`](ssmcc.gw),
[`xccdc.gw`](xccdc.gw) and [`zdd/zdd.gw`](zdd/zdd.gw). See
[The sources are literate programs](#the-sources-are-literate-programs) below.

## The library

```go
package main

import (
    "fmt"
    "strings"

    cells "github.com/sjnam/dancing-cells"
)

func main() {
    input := `a b c d e f g
c e
a d g
b c f
a d f
b g
d e g
`
    xc := cells.NewXCC()
    res := xc.Dance(strings.NewReader(input))

    for sol := range res.Solutions {
        for _, opt := range sol {
            fmt.Println(opt) // opt is a []string, for example [a d f]
        }
    }
}
```

- `NewXCC()` returns an `*XCC`. With `Debug = true` it prints, as dlx does, a
  summary of the input and closing statistics on stderr.
- `Dance(io.Reader) *Result` reads DLX text and returns
  `Result{ Solutions <-chan []Option, Heartbeat <-chan string }`.
- `Option` is a `[]string`: the names of the option's items (a colored
  secondary item comes out as `name:c`). The list is always in input order, so
  positions such as `opt[0]`, `opt[1]`, … can be relied on (the one exception
  is `NewXCCDC`, described below).
- The search runs in a goroutine and pauses at every send, so whoever ranges
  over `Solutions` sets the pace. `WithContext(ctx)` stops the search when
  `ctx` is cancelled (so you can, for instance, take the first solution and
  stop without leaking anything).

### Cheapest covers (`Minimize`)

If every option has a cost and you want the cheapest cover rather than all of
them, use `Minimize` instead of `Dance`.

```go
xc := cells.NewXCC()
res := xc.Minimize(strings.NewReader(input), func(o int, opt cells.Option) int {
    return price(opt) // o is the option's number: 1, 2, … in input order
})
for sol := range res.Solutions {
    // each cover that arrives is strictly cheaper than the one before; the last is optimum
}
```

- The cost function is called once per option, right after the input has been
  read.
- This is branch and bound. A branch that cannot beat the best cover so far is
  abandoned, so `Solutions` delivers a strictly improving chain.
- Every primary item is charged a *tax*, an idea taken from Knuth's
  [`DLX5`](https://www-cs-faculty.stanford.edu/~knuth/programs/dlx5.w): the
  tax of an item is the cost of the cheapest option in its set. Every cover
  pays each tax exactly once, so the sum of the taxes of the items not yet
  covered is a lower bound that comes for free. That bound is always on. It
  is also what allows negative costs in XCC.
- The taxes are put to work a second time. At each node, the search deletes
  the options that the node can no longer afford: those whose net cost (cost
  minus tax) is not less than the cutoff minus the cost so far minus the taxes
  still due. `DLX5` does this by keeping each item's list sorted, which sparse
  sets cannot do, because they swap cells at every deletion. So here all the
  options are sorted once, in a single line, and each node carries on from
  where its parent stopped. The branching rule then counts only affordable
  options, and so does `Bound`.
- `xc.Best = k` asks for the *k* cheapest covers instead of one. A cover then
  arrives whenever it is cheaper than the *k*th cheapest seen so far, and when
  the search is over, the *k* cheapest that arrived are the *k* cheapest covers
  of the problem. With *k* greater than 1 the chain is no longer monotone.
- `xc.Bound = func(f cells.Frame) int { … }` supplies, at each node, a lower
  bound on the cost of *completing* the partial cover. It must never
  overestimate. Ranging over `f.Live` yields the surviving (item, option)
  pairs, which `f.Cost(opt)` and `f.Name(item)` read; `f.Need(item)` says how
  many more times the item must be covered (always 1 in XCC). The search uses
  the larger of `Bound` and the taxes. With `Bound` nil, the taxes alone
  prune.
- **`NewMCC()` has it too.** It has the same `Minimize`, `Best` and `Bound`;
  there `Need` can exceed 1, which is the whole reason for that field. Taxes
  are levied only on items whose multiplicity is fixed (`2|a`, not `1:2|a`),
  because only such items are covered the same number of times in every
  cover. An option that contains no such item cannot be given a negative
  cost; if it is, `Minimize` panics. `NewXCCDC()` has no `Minimize`: it counts
  covers but does not price them.
- `Dance` touches none of this.

### Input format (DLX)

The first line that is not a comment lists the item names: the primary items,
then `|`, then the secondary items (secondary items can take colors in
options). Each line after that is one option. A line that begins with `|` is
a comment.

### Multiplicities (`NewMCC`)

`NewMCC()` returns an `*MCC` with the same `Dance`/`Result`/`Option` API, but
lets a primary item be covered a *range* of times (Knuth's SSMCC, with binary
branching). Put the multiplicity in front of the name in the item line, as
`low:high|name` or `high|name`; the default is `1:1`. For example, `2|a` says
that item `a` must be covered exactly twice. Left at its defaults, it solves
ordinary XCC, so it subsumes `NewXCC` (the Partridge example uses it).

### Domain consistency (`NewXCCDC`)

`NewXCCDC()` returns an `*XCCDC`. It answers the same question as `NewXCC()`,
with the same `Dance`/`Result`/`Option` API and the same input, but it looks
much further ahead. This engine maintains **domain consistency**: if merely
*using* an option would leave some primary item elsewhere without options,
the option is thrown out on the spot, and the clearing ripples on until the
options left at every item can support one another. In effect it reruns
`DLX-PRE` at every node, all the way down.

```go
dc := cells.NewXCCDC()
for sol := range dc.Dance(strings.NewReader(input)).Solutions {
    // the same covers as NewXCC() finds, usually with far fewer nodes
}
fmt.Println(dc.Nodes(), dc.Updates(), dc.Purges())
```

Nodes become more expensive, and far fewer. Which way the trade goes is a
property of the problem, not of the engine. Here are two examples of this
repository, each solved by both engines:

| Problem | XCC | XCCDC |
| --- | --- | --- |
| `examples/filomino/15x15.filomino.dlx` | 133,639 nodes, 11.1 s | **82 nodes, 54 ms** |
| `examples/pentominoes/8x8.dlx` | 93,833 nodes, **0.32 s** | 12,295 nodes, 2.0 s |

Two differences from `NewXCC()` are worth knowing. `Purges()` counts the
options that domain consistency has cleared away, and `Debug = true` reports
how many of them went before the first branch was even taken. And since this
engine wants every option to start with a primary item, moving nodes at input
time when it does not, an option written with a secondary item first is
*reported* with its first primary item in front; the rest keeps input order.
There is no `Minimize`.

### Counting without listing (`ZDD`)

The three engines above hand over solutions one at a time. That is the wrong
shape for a problem with 10¹⁶ solutions, so [`zdd/`](zdd) is a fourth engine
that returns all the solutions at once as a **ZDD**, a decision diagram whose
paths are exactly the exact covers. It puts Knuth's
[`DLX6`](https://www-cs-faculty.stanford.edu/~knuth/programs/dlx6.w) idea
(after a 2017 paper by Nishino, Yasuda, Minato and Nagata) on top of sparse
sets: once some options have been chosen, the remaining subproblem depends
only on *which items are left*, so a search that remembers the subproblems it
has solved never solves the same one twice. The diagrams come from
[`sjnam/bdd`](https://github.com/sjnam/bdd), a Go port of Knuth's `BDD15`.

```go
import zdd "github.com/sjnam/dancing-cells/zdd"

d := zdd.New().Dance(strings.NewReader(input))
fmt.Println(d.Count())                 // *big.Int — one walk over the diagram
fmt.Println(d.Nodes())                 // the size of the diagram
best, weight, _ := d.MaxWeight(w)      // the heaviest cover, with no search
one, _ := d.Random(rnd)                // uniformly at random over all covers
for sol := range d.Solutions() { … }   // still one at a time, if you like
z, root := d.ZDD()                     // the bdd handle, for everything else
```

Like the other engines, the solver branches on the item with the fewest
options. Turning `MRV` off makes it branch on the lowest-numbered live item
instead, which is Knuth's exercise 7.2.2.1–264. The diagram that comes back is
the same either way, since a reduced, ordered ZDD is determined by its family
of sets and the variable order; but on long, thin regions that sweep is
cheaper.

Whether this pays is a property of the problem, not of the engine. The
search-node column counts what this engine visits, and the saving is what the
other engines, which have no cache, would visit, divided by that. The two
largest boards are estimates, since nobody is going to volunteer to list
5.3 × 10¹⁶ tilings. The cache wins by the factor by which the node count
exceeds the number of *distinct subproblems* among them.

| Problem | Solutions | Search nodes | Saving |
| --- | ---: | ---: | ---: |
| 8 × 8 dominoes | 12,988,816 | 2,317 | **21,600×** |
| 10 × 10 dominoes | 258,584,046,368 | 13,560 | **7.4 × 10⁷** |
| 12 × 12 dominoes | 5.3 × 10¹⁶ | 74,023 | **2.8 × 10¹²** |
| 6 × 10 pentominoes | 9,356 | 822,828 | 1.5× |
| Langford 11 | 17,792 | 130,724 | 1.3× |
| 8 queens | 92 | 869 | 1.1× |

Covering a uniform region breaks into small, unrelated pieces, so almost every
subproblem recurs. The twelve pentominoes are all different, so hardly
anything recurs, and paying for a cache of 700,000 signatures to save a
factor of 1.5 is a losing trade; use `NewXCC()` for problems like that. On the
other hand, counting all 258 billion tilings of the 10 × 10 board takes 36 ms
and a diagram of 13,161 nodes, and finding the heaviest of them costs another
0.8 ms. Neither is within reach of listing them one by one.

`zdd` is a package of its own so that the core stays free of dependencies:
`go get github.com/sjnam/dancing-cells` pulls in nothing, and `bdd` comes
along only when `.../dancing-cells/zdd` is imported.

## Examples

The example programs talk in Korean; their outputs below are shown as they
appear, with a word of explanation where it matters.

| Example | Run |
| --- | --- |
| N queens | `go run ./examples/queen 8` |
| Langford pairs | `go run ./examples/langford 4` |
| Pentominoes | `go run ./examples/pentominoes examples/pentominoes/6x10.dlx` |
| Sudoku | `go run ./examples/sudoku examples/sudoku/puzzles.txt` |
| Fillomino | `go run ./examples/filomino examples/filomino/10x10.filomino.dlx` |
| Zebra puzzle | `go run ./examples/zebra` |
| Partridge (multiplicities) | `go run ./examples/partridge 8` |
| Domino tilings (ZDD) | `go run ./examples/domino -aztec 8` |
| Word search | `go run ./examples/wordsearch examples/wordsearch/movie.txt 13 13` |
| Five words covering twenty-four letters | `go run ./examples/words examples/words/sgb-words.txt 5` |
| Cheapest transversal of a Latin square | `go run ./examples/transversal -plain 11` |
| A partridge with a hollow heart | `go run ./examples/hollow -z 16` |
| Exact-cover preprocessing (Knuth's DLX-PRE) | `go run ./examples/dlx-pre < examples/pentominoes/6x10.dlx` |
| Symmetric word cubes as DLX | `cd examples/word-cube-dlx && go run . sgb-words.txt > wordcube.dlx` |

Each example builds its problem as DLX text, or reads it from a file, hands it
to `Dance`, and drains `Solutions`, in the same style as the dlx examples.
Item names and colors are strings of any length (multibyte ones too), so the
zebra puzzle (`N0:England`) and a Korean word search work as they are. The
Partridge puzzle, which needs multiplicities, is solved with `NewMCC`. With
that, every dlx example has been carried over to dancing cells.

The last two rows are of a different kind: they do not call the library, they
only process DLX text. [`dlx-pre`](examples/dlx-pre/dlx-pre.gw) is a port of
Knuth's DLX-PRE: it reads a problem and writes an equivalent one with useless
options and items removed, which can go straight to `Dance`.
[`word-cube-dlx`](examples/word-cube-dlx/word-cube-dlx.gw) writes the
symmetric word cube as an XCC problem with 15+35 items, and records a race
against a hand-written backtrack. Both came over from
[gweb-examples](https://github.com/sjnam/gweb-examples) in November 2026.

### Langford pairs

````console
$ go run ./examples/langford 4
[2 3 4 2 1 3 1 4]
````

### Pentominoes

- The twelve pieces: **O P Q R S T U V W X Y Z**

````console
$ cd examples/pentominoes
$ go run pentominoes.go 8x8.dlx
1:
Q Q X U U V V V
Q X X X U V Z Z
Q R X U U V Z S
Q R R . . Z Z S
R R Y . . W S S
Y Y Y Y W W S T
P P P W W T T T
P P O O O O O T

2:
Q Q X U U V V V
Q X X X U V Z Z
Q S X U U V Z O
Q S T . . Z Z O
S S T . . W W O
S T T T W W R O
P P P Y W R R O
P P Y Y Y Y R R

3:
Q Q X U U V V V
Q X X X U V Z Z
Q S X U U V Z Y
Q S T . . Z Z Y
S S T . . W Y Y
S T T T W W R Y
P P P W W R R R
P P O O O O O R

...
````

### N queens

````console
$ go run ./examples/queen 8
1:
. . . Q . . . .
. . . . . Q . .
. . . . . . . Q
. . Q . . . . .
Q . . . . . . .
. . . . . . Q .
. . . . Q . . .
. Q . . . . . .

2:
. . . Q . . . .
. Q . . . . . .
. . . . . . . Q
. . . . . Q . .
Q . . . . . . .
. . Q . . . . .
. . . . Q . . .
. . . . . . Q .

...
````

### Sudoku

````console
$ cd examples/sudoku
$ go run sudoku.go puzzles.txt
Q[    1]: ..43..2.9..5..9..1.7..6..43..6..2.8719...74...5..83...6.....1.5..35.869..4291.3..
A[    1]: 864371259325849761971265843436192587198657432257483916689734125713528694542916378
Q[    2]: .4.1...5.1.7..396.52...8..........17...9.68..8.3.5.62..9..6.5436...8.7..25..971..
A[    2]: 346179258187523964529648371965832417472916835813754629798261543631485792254397186
Q[    3]: 6..12.384..8459.72.....6..5...264.3..7..8...694...3...31.....5..897.....5.2...19.
A[    3]: 695127384138459672724836915851264739273981546946573821317692458489715263562348197
Q[    4]: 4972.....1..4....5....16.9862.3...4.3..9.......1.726....2..587....6....453..97.61
A[    4]: 497258316186439725253716498629381547375964182841572639962145873718623954534897261
Q[    5]: ..591.3.8..94.3.6..275..1...3....2.1...82...7..6..7..4....8....64.15.7..89....42.
A[    5]: 465912378189473562327568149738645291954821637216397854573284916642159783891736425
...
Q[70098]: ..2.....9.3...25....61..37..........2..4..13...7..6.4...18.....76...54....9..76..
A[70098]: 472653819138792564956148372694531287285479136317286945521864793763915428849327651
Q[70099]: .3............1..87..58........24.5..4.8739....36.....9.......2..5..2.912.....7.4
A[70099]: 438297165659431278721586349167924853542873916893615427974168532385742691216359784
Solving took: 2.142709417s
````

### Fillomino

````console
$ cd examples/filomino

| ..3.3...3.
| ..131...43
| 64...141..
| .6...4.4..
| 64...141..
| ..434...12
| ..3.3...2.
| ..434...12
| 24...161..
| .2...6.6..

$ go run filomino.go 10x10.filomino.dlx
3 3 3 1 3 3 2 2 3 3
4 4 1 3 1 3 4 4 4 3
6 4 4 3 3 1 4 1 2 2
6 6 6 6 4 4 1 4 4 4
6 4 3 3 4 1 4 1 4 2
4 4 4 3 4 3 4 4 1 2
3 3 3 1 3 3 4 2 2 1
2 4 4 3 4 4 6 6 1 2
2 4 4 3 4 1 6 1 3 2
1 2 2 3 4 6 6 6 3 3
````

### Word search

What is a word search? <https://thewordsearch.com/>

The words always land in the same places, but the leftover cells are filled
with random letters, so no two runs print the same board. The first board
hides Korean film titles; the second, the names of mathematicians.

````console
$ cd examples/wordsearch
$ go run wordsearch.go movie.txt 13 13
1:
봄여름가을겨울그리고봄섬차
뎷억추의인살밀인스시아오열
사전운시택양인호며박븃다국
장횬란장벌쟝여변리쥐마간설
화것이시와칔의친날생더은엽
홍의파제죄생변절휘인이날기
련나부국께활해한기한보봄적
골는산괠함의뭀금극콤드멼인
막수행기과발밤자태달올퍔그
동복적생신견과씨정수오명녀
투아의충친구낮강원도의힘량
컴가공괴날진빠에물우가지돼
웰씨공궠물게하대위게하밀은

$ go run wordsearch.go mathematicians.txt 15 15
1:
W E I E R S T R A S S T S M H
A Z L H C A N T O R R J U V R
O T T E N N E S N E J D I U E
Y E P E R R O N V R N C N P Q
S E J T L E I T S A A G E O R
F F O K R A M P R O E I B R H
P D H U R W I T Z N K H O E I
L G D S V K R Z A S Y E R T L
E N R Y W E K L W L S R F S B
S I A A B U A O X E T M P E E
N L M O M T K Z T R E I P V R
E L A L A N D A U O R T O L T
H E D C I T B T K B N E N Y I
X M A M R E H S I A L G K S L
R V H X L T F F O H H C R I K
````

### Zebra puzzle

Five people, from five different countries, have five different occupations,
own five different pets, drink five different beverages, and live in a row of
five houses of five different colors.

- The Englishman lives in the red house.
- The painter comes from Japan.
- The yellow house holds a diplomat.
- The coffee lover's house is green.
- The Norwegian's house is the leftmost.
- The dog's owner is from Spain.
- The milk drinker lives in the middle house.
- The violinist drinks orange juice.
- The white house is just left of the green one.
- The Ukrainian drinks tea.
- The Norwegian lives next to the blue house.
- The sculptor breeds snails.
- The horse lives next to the diplomat.
- The nurse lives next to the fox.

Who tames the zebra, and who prefers to drink just plain water?

````console
$ go run ./examples/zebra
Norway      Ukraine     England     Spain       Japan
diplomat    nurse       sculptor    violinist   painter
fox         horse       snail       dog         zebra
water       tea         milk        orange      coffee
yellow      blue        red         white       green
````

### Partridge puzzle

````console
$ go run ./examples/partridge 9
┌─────────────────┬───────────────┬─────────────────┬─────────────────┬───────────┬───────┐
│                 │               │                 │                 │           │       │
│                 │               │                 │                 │           │       │
│                 │               │                 │                 │           │      4│
│                 │               │                 │                 │           ├───────┤
│                 │               │                 │                 │          6│       │
│                 │               │                 │                 ├───────────┤       │
│                 │              8│                 │                 │           │      4│
│                9├─────┬─────────┤                9│                9│           ├───────┤
├─────────────┬───┤     │         ├───────┬─────┬───┴───────┬─────────┤           │       │
│             │  2│    3│         │       │     │           │         │           │       │
│             ├───┴─────┤         │       │    3│           │         │          6│      4│
│             │         │        5│      4├─────┤           │         ├───┬───────┴───────┤
│             │         ├─────────┴───────┤     │           │        5│  2│               │
│             │         │                 │    3│          6├─┬───────┴───┤               │
│            7│        5│                 ├─────┴───┬───────┴─┤           │               │
├───────────┬─┴─────────┤                 │         │         │           │               │
│           │           │                 │         │         │           │               │
│           │           │                 │         │         │           │               │
│           │           │                 │        5│        5│          6│              8│
│           │           │                 ├─────────┴─────┬───┴───────────┼───────────────┤
│          6│          6│                9│               │               │               │
├───────────┴─┬─────────┴───┬─────────────┤               │               │               │
│             │             │             │               │               │               │
│             │             │             │               │               │               │
│             │             │             │               │               │               │
│             │             │             │               │               │               │
│             │             │             │              8│              8│              8│
│            7│            7│            7├───────────────┼───────────────┼───────────────┤
├─────────────┼─────────────┼─────────────┤               │               │               │
│             │             │             │               │               │               │
│             │             │             │               │               │               │
│             │             │             │               │               │               │
│             │             │             │               │               │               │
│             │             │             │               │               │               │
│            7│            7│            7│              8│              8│              8│
├─────────────┴───┬─────────┴───────┬─────┴───────────┬───┴─────────────┬─┴───────────────┤
│                 │                 │                 │                 │                 │
│                 │                 │                 │                 │                 │
│                 │                 │                 │                 │                 │
│                 │                 │                 │                 │                 │
│                 │                 │                 │                 │                 │
│                 │                 │                 │                 │                 │
│                 │                 │                 │                 │                 │
│                9│                9│                9│                9│                9│
└─────────────────┴─────────────────┴─────────────────┴─────────────────┴─────────────────┘
````

### Counting domino tilings

This is the one example built on the `zdd` engine, and one that could not
exist without it. The 8 × 8 board has 12,988,816 domino tilings, the 12 × 12
board 53,060,477,521,960,000, and the Aztec diamond of order *n* exactly
2^(*n*(*n*+1)/2): numbers that listing could never reach. The program counts
them, checks the count against Kasteleyn's product formula (an exact power of
2 for the Aztec diamond), draws one tiling chosen uniformly from all of them,
and, given a weight for every cell, finds the heaviest tiling. That solves
maximum-weight perfect matching with a single walk over the diagram.

The output below reads: Aztec diamond of order 10, 220 cells, 400 domino
positions; 36,028,797,018,963,968 tilings; the numbers of diagram nodes,
search nodes, cache signatures and cache hits; the power of 2, which checks
out; and one tiling drawn uniformly at random (score 2400).

````console
$ go run ./examples/domino -aztec 10
아즈텍 다이아몬드 차수 10: 칸 220개, 도미노 자리 400개
덮는 방법: 36,028,797,018,963,968가지
  다이어그램 마디 1245866개, 탐색 마디 1118227개, 서명 870349개, 적중 247786번
  2^(n(n+1)/2) = 36,028,797,018,963,968 ... 맞다

고르게 뽑은 덮기 하나 (점수 2400):
                  ┌───┐
                ┌─┴─┬─┴─┐
              ┌─┴─┬─┴─┬─┴─┐
            ┌─┴─┬─┴─┬─┴─┬─┴─┐
          ┌─┴─┬─┼─┬─┼─┬─┼─┬─┴─┐
        ┌─┴─┬─┤ │ │ │ │ │ ├─┬─┴─┐
      ┌─┼───┤ ├─┴─┼─┼─┼─┼─┤ ├───┼─┐
    ┌─┤ ├───┼─┴─┬─┤ │ │ │ ├─┼─┬─┤ ├─┐
  ┌─┤ ├─┼─┬─┼───┤ ├─┼─┴─┼─┤ │ │ ├─┤ ├─┐
┌─┤ ├─┤ │ │ ├─┬─┴─┤ ├───┤ ├─┼─┼─┤ ├─┤ ├─┐
│ ├─┤ ├─┼─┴─┤ ├─┬─┴─┼─┬─┴─┤ │ │ ├─┤ ├─┤ │
└─┤ ├─┤ ├─┬─┴─┤ ├───┤ ├───┼─┴─┼─┤ ├─┤ ├─┘
  └─┤ ├─┤ ├─┬─┼─┴─┬─┴─┼───┼───┤ ├─┤ ├─┘
    └─┤ ├─┤ │ ├─┬─┼───┼───┼─┬─┴─┤ ├─┘
      └─┤ ├─┼─┤ │ ├─┬─┴─┬─┤ ├───┼─┘
        └─┤ │ ├─┴─┤ ├───┤ ├─┴─┬─┘
          └─┼─┴─┬─┴─┼───┼─┴─┬─┘
            └─┬─┴─┬─┴─┬─┴─┬─┘
              └─┬─┴─┬─┴─┬─┘
                └─┬─┴─┬─┘
                  └───┘
````

Look at the four corners of that random tiling. They have frozen into a
uniform pattern like brickwork, and the disorder survives only inside a
circle in the middle. That is the **arctic circle** (Jockusch, Propp, Shor,
1998), and seeing it takes a sample drawn uniformly from 3.6 × 10¹⁶ tilings:
one walk over the diagram, and impossible any other way.

The mutilated chessboard shows the other side. The `-cut` flag removes two
opposite corners, and the answer comes back as 0, with a one-node diagram, in
a few milliseconds.

### Five words covering twenty-four letters

The file `sgb-words.txt` is the Stanford GraphBase list of 5757 five-letter
English words. Five of them fill twenty-five letter positions; can those
positions cover twenty-four different letters of the alphabet? (Twenty-five
is impossible: this list has no five words that are pairwise disjoint.) The
essay is [`examples/words/words.gw`](examples/words/words.gw).

Each line below notes which letter is used twice (or which word repeats a
letter of its own) and which two letters are missing; `해 8개` means "8
solutions".

````console
$ go run ./examples/words examples/words/sgb-words.txt 8
frock glitz nymph squab vowed   (o를 두 번, j x 빠짐)
frock squab veldt whomp zingy   (o를 두 번, j x 빠짐)
frock glitz nymph squab vexed   (vexed 안에서 겹침, j w 빠짐)
foxed glitz nymph squab wreck   (e를 두 번, j v 빠짐)
fjord glitz nymph squab wreck   (r를 두 번, v x 빠짐)
frock glitz jived nymph squab   (i를 두 번, w x 빠짐)
frock glitz nymph squab waved   (a를 두 번, j x 빠짐)
foxed glitz nymph squab wrack   (a를 두 번, j v 빠짐)
해 8개
````

Giving `0` instead of `8` lists them all: 9592 answers, in about 40 seconds.
The solver itself returns 8132, one for each set of letters, and each of those
is expanded into the words that make it up, because anagrams such as `stack`
and `tacks` have the same letters and can replace each other in an answer.

### Hungarian Dance No. 5

This is the first of two examples that use `Minimize` and `Bound`. A
*transversal* of a Latin square picks one cell in every row, every column and
every symbol. Those are three "exactly once" constraints, so it is an exact
cover with 3n items and n² options. Give every cell a cost, and the question
becomes: which transversal is cheapest?

The lower bound is the heart of it. Forget the symbols, and what is left is
the minimum-cost assignment of live rows to live columns, which the Hungarian
algorithm solves *exactly* in O(n³). Dropping a constraint can only make the
answer cheaper, so it is a valid lower bound; and since it is the exact
optimum of a subproblem rather than an estimate, it is a strong one. Branch
with dancing cells, bound with the Hungarian algorithm. The essay, which
starts from Brahms, calls this the *Hungarian Dance technique*: a name for
the place where two existing algorithms mesh, not a new procedure.

The output below ends with: the cheapest transversal costs 1296, found with
122 nodes in 1 ms; without the bound, 155 nodes.

````console
$ go run ./examples/transversal -plain 9
   0:81   1:887   2:847    3:59  [ 4:81]  5:318   6:425   7:540   8:456
   ...
가장 싼 횡단의 값 1296, 노드 122개, 1ms
하한 없이는 노드 155개, 0s
````

This square is the Cayley table of Z_n, so by Hall–Paige it has transversals
only when n is odd (their numbers also agree with OEIS A006717: 15, 133, 2025
and 37851 for n = 5, 7, 9 and 11). The bound earns more as the problem gets
harder.

| n | Taxes and sweep only | Hungarian | Ratio |
| --: | --: | --: | --: |
| 13 | 1,478 / 2ms | 535 / 3ms | 3× |
| 15 | 13,654 / 14ms | 3,926 / 23ms | 3× |
| 17 | 73,253 / 67ms | 9,374 / 42ms | 8× |
| 19 | 183,635 / 231ms | 37,801 / 216ms | 5× |
| 21 | 1,412,610 / 1.80s | 133,554 / 930ms | 11× |
| 23 | 7,915,018 / 11.3s | 706,998 / 5.57s | 11× |
| 25 | 40,935,232 / 68.2s | 1,955,438 / 18.3s | **21×** |

A Hungarian node costs 6–9 µs against 1.3–1.7 µs for the other, so the bound
starts paying for itself somewhere between n = 17 and 19. At n = 25 it is four
times faster by the wall clock. Without the bound n = 25 takes over a minute;
with it, n = 27 takes 1 min 20 s, n = 29 4 min 25 s, and n = 31 5 min 18 s. So
it pushes the wall from about n = 25 to about n = 30. And when n is even it
does nothing at all: with no transversal there is never a cutoff to beat, and
branch-and-*bound* does its work only once it has something to beat.

The left-hand column used to be a search with no bound of any kind. At n = 19
it took 117 million nodes and 19.5 s, a ratio of 1429× and 39× by the wall
clock. Then the engine learned two things from Knuth's `DLX5` (see
[Cheapest covers](#cheapest-covers-minimize)). The first, taxes, shrank that
column twentyfold for free. The essay points out why taxes are so strong
here. With the items in the order rows, columns, symbols, the taxes subtract
each row's minimum and then each column's minimum, which is exactly the row
and column reduction that opens the Hungarian algorithm; and then they reduce
the symbols too, the very axis the Hungarian bound ignores. The second, the
sweep, deletes at every node the options that node can no longer afford, so
the branching rule counts only live choices; that shrank the column by about
another thirty times (from 50 million nodes to 1.4 million at n = 21). The
ratio that remains is earned by two things the Hungarian bound has and the
other lacks: the augmentation phase after the reduction, and redoing all of
it, at every node, on the cells still alive. The bound profits from the sweep
as well, since it now solves the assignment problem on the cells that
survived the sweep.

And there is a ceiling, which the essay now states plainly. The ratio is
measured against *the same program with only taxes and the sweep*, not
against the state of the art. A minimum-cost transversal is all too easy to
write as an integer program, and written that way its LP relaxation is almost
tight. Any decent MILP solver finishes n = 27, where this program spends 1 min
20 s, in about a second, with hardly any branching. Ours throws away a whole
axis and settles about 40% below the optimum, while the LP keeps all three
and falls short by less than 10%. That the Hungarian algorithm solves our
relaxation *exactly* and that our relaxation is *good* turned out to be two
different statements. The technique is a frame worth knowing, but this is not
the field where it earns its keep.

Hanging the same hook on MCC was the harder part. With binary branching,
abandoning a branch is safe only where the forced stack is empty. Otherwise
the next node picks up the leftover entries as its own forced moves, and
there a forced move is not a branch: it admits one option and never tries the
other way. The answer stays plausible and merely stops being the cheapest. It
was caught only by checking against brute-force answers to thousands of
random problems.

### A partridge in a pear tree

The other example that uses `Minimize`, and the one that puts `Need` to work.
The [Partridge puzzle](examples/partridge) packs *k* squares of size *k*×*k*,
for *k* = 1…*n*, into a square of side *n*(*n*+1)/2; since
1³+⋯+*n*³ = (1+⋯+*n*)², the areas match. The smallest order with a solution
is 8. Now add costs. Mark a *z*×*z* zone at the center of the board, and
charge 1 for every piece that lies **wholly** inside it. A cover of cost 0 is
a board where every piece straddles the zone's border: a *hollow heart*.

Pencil and paper settle half the question. A piece of side at most *n*
reaches at most *n*−1 beyond any cell it covers, so a cell that far or
farther inside the zone can be covered only by a piece trapped in the zone.
Those *trapped cells* form a (*z*−2*n*+2)×(*z*−2*n*+2) block, which is
nonempty as soon as *z* ≥ 2*n*−1.

> A hollow heart is possible only when *z* ≤ 2*n*−2.

The lower bound is what made that argument move. Ranging over `Frame.Live`,
it picks, for every uncovered cell, the cheapest option that still covers it;
keeps only the nonzero ones that lie at Chebyshev distance *n* or more from
one another, so that no single piece can pay for two; and adds up their
costs. That finds cells that were free at first and become trapped as options
die. On the board of order 8 (36×36), with two minutes allowed:

| z | Minimum | Taxes and sweep only | `Need` bound | Trapped-cell bound |
| --: | --: | --: | --: | --: |
| 8 | 0 | 7,347 / 139ms | 7,347 / 1.76s | 7,347 / 1.78s |
| 12 | 0 | 9,128 / 156ms | 9,128 / 2.09s | 9,128 / 2.06s |
| 14 | ≤ 1 | — | — | — |
| 16 | **1** | **7,413 / 132ms** | 7,413 / 1.74s | 7,413 / 1.77s |

With a zone of *z* ≤ 12 a cover of cost 0 turns up almost at once, the cutoff
drops to 0, and every branch dies at `cost + rest >= cutoff`, so the bound is
pure overhead.

With *z* = 16 the story changed after the essay was first finished. Without a
bound, two minutes and 6.4 million nodes proved nothing, and the
trapped-cell bound brought the tree down in under two seconds. Then the
engine began to tax items (see [Cheapest covers](#cheapest-covers-minimize)),
and now a search with no `Bound` at all finishes in 0.13 s. The taxes do the
pencil argument on their own. Every option that covers a trapped cell costs
1, so that cell's tax is 1. The other three cells of the block pay nothing,
because each shares a piece with the first cell, and that piece has already
been cut to net cost 0: exactly the double counting that the trapped-cell
bound avoided by keeping its cells *n* or more apart. With a bound of 1 at the
root and a cover of cost 1 in hand, the tree dies. Taxes are levied once, at
input time, so they cannot see cells that become trapped *during* the search.
For a while that was what the handwritten bound added: 9% fewer nodes, at
eleven times the time. Then the engine began to sweep away, at every node,
the options it can no longer afford; and a cell trapped during the search is
just a cell whose last affordable option has just been swept away, so the
branch dies right there. Now all three columns visit the same nodes. Whatever
the handwritten bound has left would be the case of several distant cells
trapped *together*, since the sweep looks at one cell at a time, where their
costs add up; on this board, though, that does not pay.

The `Need` bound (*size k still needs t more pieces, but only u of its
surviving placements are free, so t−u must be paid*) reads `Frame.Need`, and
it makes sense only with multiplicities. Here, honestly, it does not pay: a
piece is trapped or not depending on **where** it lands, and lumping
placements together by size cannot see that. Both bounds sit behind
`-bound`, so the table above can be measured again.

The zone *z* = 14 = 2*n*−2 is still open. Cost 1 is found in two seconds, but
cost 0 is neither found nor ruled out. It is the largest zone that the pencil
argument allows, and the last place where the bound returns 0 at the root.
There are no trapped cells at the root, so the taxes are 0 there too. Once a
cover of cost 1 has been found, the sweep deletes every option of cost 1, and
what remains is the bare exact-cover question *can the free placements alone
tile the board?* Even that does not finish within two minutes.

The essay is [`examples/hollow/hollow.gw`](examples/hollow/hollow.gw). Its
output reports the number of trapped pieces in each improving cover, with the
nodes and time so far:

````console
$ go run ./examples/hollow -z 16
갇힌 조각 2개 (노드 7331개, 1.727s)
갇힌 조각 1개 (노드 7399개, 1.741s)
...
갇힌 조각 1개, 노드 7413개, 1.749s
````

## The sources are literate programs

The engines are written in the
[literate programming](https://en.wikipedia.org/wiki/Literate_programming)
style that Knuth invented to write `TeX`, the same tradition in which the
ported `SSXCC` and `SSMCC` stand: Knuth himself wrote them in literate
`CWEB`. And just as Knuth kept `DLX1`, `DLX2` and `DLX3` as separate programs
rather than one program with flags, so do we.

| Document | What it is |
| --- | --- |
| [`dcells.gw`](dcells.gw) | The common base: the public API (`Option`, `Result`, `Frame`), the node array on which the XCC and MCC engines both dance, and the `DLX` scanner. Its first pages tell the story of sparse sets. |
| [`ssxcc.gw`](ssxcc.gw) | The **XCC** engine: exact covering with colors, *d*-way branching, and a final chapter on cheapest covers. It reads on its own from start to finish. |
| [`ssmcc.gw`](ssmcc.gw) | The **MCC** engine: multiplicities, binary branching, and its own chapter on cheapest covers. It likewise stands alone. |
| [`xccdc.gw`](xccdc.gw) | The **XCC** engine again, this time maintaining domain consistency: witnesses, trigger lists, ages and hints, and a search in which one step spans several levels. It too stands alone, down to a node type of its own. |
| [`zdd/zdd.gw`](zdd/zdd.gw) | The **ZDD** engine: the same search, memoized by the signature of the remaining items, returning the family of all solutions as a decision diagram. It is a package of its own, and the only document that depends on another library. |

The first four tangle into the single Go package `dcells`, so `NewXCC()`,
`NewMCC()` and `NewXCCDC()` all come with one import. The fifth is the
package `dcells/zdd` beside it.

Three Makefiles drive the GWEB tools, one for each part of the repository:
the [library](Makefile), the [examples](examples/Makefile), and the
[exercise readings](taocp-7.2.2.1-exercises/Makefile). Each stands alone, and
each has the same targets.

```sh
make            # gtangle the .gw files into .go, then build
make pdf        # typeset every document with gweave
make clean      # remove generated files, but keep the committed ones
```

So a fresh clone is set up with

```sh
make && make -C examples && make -C taocp-7.2.2.1-exercises
```

The real sources are the `.gw` files. Every `.go` that has a `.gw` beside it,
and every typeset document, is generated, so a fresh clone should run that
first. Still, two kinds of generated file are committed. One is the five
generated `.go` files, so that the package can be imported without running
GWEB. The other is the `verify.pdf` of each exercise reading, so that it too
can simply be read. Neither should be edited by hand. `gtangle` emits `//line`
directives, so the Go compiler's errors point straight at the lines of the
`.gw` file they came from.

The five documents above and the example documents below are all written in
Korean and typeset with `luatex` (kotexgweb); only the exercise readings are
in English. The examples are literate programs too, but what they explain is
not the engine but *modeling*: how a puzzle becomes items and options, which
items are primary and which secondary, and what the colors were made to mean.
All fourteen live in `examples/<name>/<name>.gw`. Three of them record new
work and read as essays; each of the others sets out one idea of modeling.

| Document | What it is |
| --- | --- |
| [`examples/domino/domino.gw`](examples/domino/domino.gw) | Counting domino tilings with the `zdd` engine: checking Kasteleyn's formula against exact counts, seeing the arctic circle in a uniformly drawn tiling of the Aztec diamond, and finding a maximum-weight matching by walking the diagram rather than by search. |
| [`examples/words/words.gw`](examples/words/words.gw) | How *are there five five-letter words that cover twenty-four letters of the alphabet?* becomes DLX input. The answer: colors alone, with no multiplicities, hold the number of words to exactly five. |
| [`examples/transversal/transversal.gw`](examples/transversal/transversal.gw) | *Hungarian Dance No. 5*: the cheapest transversal of a Latin square, branched with dancing cells and bounded with the Hungarian algorithm. Where to look for a lower bound, why this one is exact, and where else the trick applies. |
| [`examples/hollow/hollow.gw`](examples/hollow/hollow.gw) | *A Partridge in a Pear Tree*: how large a hole can the Partridge puzzle keep at its center? A geometric lower bound that turns a hopeless search into a two-second proof, and a `Need` bound that, honestly, does not pay. |
| [`examples/queen/queen.gw`](examples/queen/queen.gw) | *n* queens: the cleanest illustration of primary versus secondary items. Rows and columns must be covered exactly once, diagonals at most once. It also shows why the *order* of the item line matters, since the leftmost item wins a tie in the branching rule. With `-s`, Takaken's eight symmetries trim the options and cut the engine's work to a quarter. |
| [`examples/langford/langford.gw`](examples/langford/langford.gw) | Langford pairs: exact cover with nothing else, no secondary items and no colors. The one subtlety is breaking the mirror symmetry, which needs an *odd* value, and a count that says so. |
| [`examples/pentominoes/pentominoes.gw`](examples/pentominoes/pentominoes.gw) | The twelve pentominoes: a problem whose options are made elsewhere, so this essay is not about writing options but about reading a `.dlx` file and its conventions. |
| [`examples/filomino/filomino.gw`](examples/filomino/filomino.gw) | Fillomino: secondary items as the *edges* of regions. That is how "two regions of the same size cannot touch" comes for free. |
| [`examples/zebra/zebra.gw`](examples/zebra/zebra.gw) | The zebra puzzle: colors as *values*. A secondary item is a blank to fill and its color is what goes there; two clues that touch the same blank must agree. Also what this representation never says (that the five countries are different) and why the answer comes out anyway. |
| [`examples/wordsearch/wordsearch.gw`](examples/wordsearch/wordsearch.gw) | Building word-search boards: colors as *letters*. Two crossing words then agree on the letter where they meet, with no code for crossings anywhere. |
| [`examples/sudoku/sudoku.gw`](examples/sudoku/sudoku.gw) | Sudoku in bulk: trimming the problem with the clues before the search starts, and an ordered fan-in that spreads a file of puzzles over every CPU and still prints in input order. |
| [`examples/partridge/partridge.gw`](examples/partridge/partridge.gw) | The Partridge puzzle: the one example that needs `NewMCC()`, since *k* pieces of size *k* is precisely a multiplicity. It also has a box-drawing printer that fits a 36 × 36 tiling into 37 lines. |
