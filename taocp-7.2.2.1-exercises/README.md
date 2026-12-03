# Careful Readings of TAOCP §7.2.2.1

Knuth's [news page](https://www-cs-faculty.stanford.edu/~knuth/news.html) asks
readers to read an exercise and its answer very carefully, and report back.
These are my reports on the nineteen exercises it listed for Section 7.2.2.1,
and on exercise 246, which Knuth asked about on 24 November 2026. I read the
first printing of Volume 4B (2022) together with its
[errata](https://www-cs-faculty.stanford.edu/~knuth/err4b.textxt).

Each directory has the report and, in `verify/`, the program that checks it, as
a literate program and its PDF.

## Results

| Exercise | Subject | What came out |
| --- | --- | --- |
| [29, 30](029-030) | search trees of Algorithm X | answer 30 fails for the one-node tree, as the errata already say |
| [55](055) | fewest clues in symmetric sudoku | confirmed; ruling out 18 and 19 clues takes seconds |
| [104](104) | perfect *n*-tone rows | confirmed; they are exactly the tables of discrete logarithms |
| [121](121) | Wang tiles that can tile the plane | confirmed, with the errata |
| [129](129) | symmetrical triangle tilings | 281,618 should be 294,457 |
| [147](147) | bricks of MacMahon's cubes | four of the six entries in the 2×2×4 line are wrong |
| [151, 152](151-152) | a single loop of path dominoes | confirmed; a second 8×12 loop is drawn |
| [196](196) | bounded permutation problems | (h) lacks two factorial signs, and its series begins with 2, not 6; (i) branches on *X*₁ before *X*₂ |
| [246](246) | partitions of the USA | on the left, \$90 becomes \$78 and \$176 becomes \$164; on the right, \$74 and \$230 stand |
| [262](262) | tilings with frozen regions | (b) lacks one item bound |
| [305, 306](305-306) | windmill dominoes | confirmed |
| [320](320) | convex shapes from tetraboloes | confirmed |
| [323](323) | skewed rectangles from tetraskews | 3648 is for the 2×22 frame; the 2×21 frame has 72 |
| [334](334) | fake Soma solutions | 13,842 should be 15,842 |
| [337](337) | dice from bent tricubes | confirmed |
| [346](346) | packing tripods | confirmed; 65/108 improves to 5/8 |
| [375](375) | incomparable dissections | the fourth diagram of (b) reaches 47, not 56 |
| [387](387) | symmetries of polycubes | examples (v) and (vi) are not minimal; there are eleven examples, not twelve |
| [432](432) | 3×3 kakuro | the hardest puzzle cannot exist; 231 is missing from a list; 4011 and 570 are wrong |
| [442](442) | hitori covers | entry (1, 1) of the range matrix is wrong |

Knuth has agreed with the corrections in 129, 147, 196, 262, 323, 334, 375, 387,
432 and 442.

## Corrections

Changes to these reports, newest first.

- **25 November 2026, [246](246).** The solver could return a cover that missed
  an item, and it overflowed on large costs. Both faults are fixed. No other
  report uses that part of the solver.
- **8 November 2026, [151, 152](151-152).** I had said that answer 152 prints no
  8×12 loop. It does, on page 459, as Knuth pointed out.
- **5 November 2026, [432](432).** The counts now use the definition of a forced
  move that Knuth sent me.
- **2 November 2026, [334](334).** I had said that the counts for the W-wall and
  the X-wall do not reproduce. They do; my program had missed some placements.
- **2 November 2026, [432](432).** I withdrew the claim that no reading of "forced
  move" can give 4011.
- **2 November 2026, the rest.** I rechecked every other discrepancy by a route
  that does not share the step that produced it. All of them stand, but the
  arguments changed in [147](147), [196](196), [387](387) and [442](442).

## Running the programs

With [GWEB](https://github.com/sjnam/gweb) installed, `make` builds them all and
`make pdf` typesets them. To run one:

```sh
cd 375/verify && gtangle verify.gw && go run . -mode all
```

The flags differ from program to program; `go run . -h` lists them.
