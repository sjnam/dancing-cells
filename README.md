# Dancing Cells

한국어 | [English](README.en.md)

정확 덮개 문제를 푸는 Go 라이브러리다. 춤추는 링크 대신 희소 집합을 쓰는 커누스의
춤추는 칸(dancing cells)으로 짰다. 쓰는 법은
[`sjnam/dlx`](https://github.com/sjnam/dlx)와 같다.

```sh
go get github.com/sjnam/dancing-cells
```

## 쓰는 법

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
    res := cells.NewXCC().Dance(strings.NewReader(input))
    for sol := range res.Solutions {
        fmt.Println(sol) // [[a d f] [c e] [b g]]
    }
}
```

입력의 첫 줄은 아이템 이름이고, 그 뒤는 한 줄이 옵션 하나다.

- 첫 줄에서 `|` 뒤에 적은 것은 부 아이템이다. 많아야 한 번 덮이며, 옵션에서
  `이름:색`처럼 색을 붙이면 색이 같은 옵션끼리는 함께 쓸 수 있다.
- 글자 `|`로 시작하는 줄은 주석이다.

해를 다 받지 않고 그만두려면 `WithContext`로 문맥을 넘기고 그것을 끊는다.

## 엔진

| 엔진 | 쓸 때 | 소스 |
| --- | --- | --- |
| `NewXCC()` | 보통의 정확 덮개 | [`ssxcc.gw`](ssxcc.gw) |
| `NewMCC()` | 한 아이템을 여러 번 덮어야 할 때 | [`ssmcc.gw`](ssmcc.gw) |
| `NewXCCDC()` | 탐색 마디가 너무 많을 때 | [`xccdc.gw`](xccdc.gw) |
| `zdd.New()` | 해가 너무 많아 늘어놓을 수 없을 때 | [`zdd/zdd.gw`](zdd/zdd.gw) |

엔진 `NewMCC`에서는 첫 줄의 아이템 앞에 덮을 횟수를 적는다. 꼭 두 번이면 `2|a`,
한 번에서 세 번이면 `1:3|a`다.

엔진 `NewXCCDC`는 마디마다 도메인 일관성을 지켜 가망 없는 옵션을 미리 버린다. 마디는
줄지만 하나하나가 비싸므로 문제에 따라 득실이 갈린다.

| 문제 | `NewXCC` 마디 | `NewXCCDC` 마디 | `NewXCCDC`의 시간 |
| --- | ---: | ---: | --- |
| 15×15 필로미노 | 133,639 | 82 | 약 200배 빠름 |
| 8×8 펜토미노 | 93,833 | 12,295 | 6~7배 느림 |

패키지 `zdd`는 모든 해를 결정 다이어그램(ZDD) 하나로 돌려준다. 10×10 판의 도미노 덮기
258,584,046,368가지를 탐색 마디 13,560개로 센다. 펜토미노처럼 부분 문제가 거의
되풀이되지 않으면 이득이 없다. 이 패키지만
[`sjnam/bdd`](https://github.com/sjnam/bdd)를 쓴다.

```go
d := zdd.New().Dance(strings.NewReader(input))
d.Count()      // 해의 개수
d.Random(rnd)  // 고르게 뽑은 해 하나
d.MaxWeight(w) // 가장 무거운 해
```

## 가장 싼 덮개

엔진 `NewXCC`와 `NewMCC`에는 `Minimize`가 있다. 옵션마다 값을 매기면 점점 싼 덮개를
내놓고, 마지막 것이 최적이다.

```go
res := cells.NewXCC().Minimize(strings.NewReader(input),
    func(o int, opt cells.Option) int { return price(opt) })
```

- 필드 `Best`를 k로 두면 가장 싼 덮개 k개를 찾는다. 이때는 나온 덮개 가운데 가장 싼
  k개가 답이다.
- 필드 `Bound`에 남은 값의 하한을 셈하는 함수를 주면 가지를 더 일찍 친다.
- 엔진 `NewMCC`에서는 덮을 횟수가 정해진 아이템이 하나도 없는 옵션에 음수 값을 매길
  수 없다.

## 예제

예제의 `.go` 파일은 저장소에 없고 [GWEB](https://github.com/sjnam/gweb)으로 만든다.
먼저 `make -C examples`를 돌린다.

| 예제 | 실행 |
| --- | --- |
| [N-퀸](examples/queen/queen.gw) | `go run ./examples/queen 8` |
| [랭포드 짝](examples/langford/langford.gw) | `go run ./examples/langford 4` |
| [펜토미노](examples/pentominoes/pentominoes.gw) | `go run ./examples/pentominoes examples/pentominoes/6x10.dlx` |
| [스도쿠](examples/sudoku/sudoku.gw) | `go run ./examples/sudoku examples/sudoku/puzzles.txt` |
| [필로미노](examples/filomino/filomino.gw) | `go run ./examples/filomino examples/filomino/10x10.filomino.dlx` |
| [얼룩말 퍼즐](examples/zebra/zebra.gw) | `go run ./examples/zebra` |
| [낱말 찾기](examples/wordsearch/wordsearch.gw) | `go run ./examples/wordsearch examples/wordsearch/movie.txt 13 13` |
| [스물넉 자를 덮는 다섯 낱말](examples/words/words.gw) | `go run ./examples/words examples/words/sgb-words.txt 5` |
| [파티지 퍼즐](examples/partridge/partridge.gw) (`NewMCC`) | `go run ./examples/partridge 8` |
| [도미노 덮기](examples/domino/domino.gw) (`zdd`) | `go run ./examples/domino -aztec 8` |
| [가장 싼 라틴 방진 횡단](examples/transversal/transversal.gw) (`Minimize`) | `go run ./examples/transversal -plain 11` |
| [가운데가 빈 파티지](examples/hollow/hollow.gw) (`Minimize`) | `go run ./examples/hollow -z 16` |
| [정확 덮개 앞손질](examples/dlx-pre/dlx-pre.gw) | `go run ./examples/dlx-pre < examples/pentominoes/6x10.dlx` |
| [대칭 단어 정육면체](examples/word-cube-dlx/word-cube-dlx.gw) | `cd examples/word-cube-dlx && go run . sgb-words.txt > wordcube.dlx` |

커누스의 TAOCP 7.2.2.1절 연습문제를 정독하고 검증한 글은
[`taocp-7.2.2.1-exercises`](taocp-7.2.2.1-exercises)에 있다(영문).

## 소스

엔진과 예제는 한글로 쓴 문학적 프로그램이다. 원본은 `.gw` 파일이고 `.go` 파일은 거기서
나오므로 손으로 고치지 않는다. 처음 읽는다면 희소 집합을 설명하는
[`dcells.gw`](dcells.gw)부터 본다.

```sh
make        # .gw에서 .go를 만들고 빌드
make pdf    # 문서를 조판
```
