# basketball-math

バスケットボールの数理的手法を検討するリポジトリ。

| ディレクトリ | 内容 |
|---|---|
| [common](common) | 共通部分（Go）。`game`: ポゼッション単位の汎用シミュレーションエンジン（モデルは `game.Offense` を実装）と試合ごとの結果 CSV（`game.ResultsCSV`）, `event`: イベントログと出力インターフェース `event.Recorder`, `linalg`, `prob` |
| [mamba-model](mamba-model) | マンバメンタリティ（外しても打ち続ける）とショットセレクションのモデル。[poteto0/mamba-model](https://github.com/poteto0/mamba-model) から移行 |
| [malkov-team-offense](malkov-team-offense) | チームオフェンスのマルコフ連鎖モデル（Fewell et al., PLoS ONE 2012 を先行研究）。Go で解析・シミュレーション、Python (uv) で可視化 |

## 開発環境

```sh
nix develop   # go 1.26, gopls, uv, python 3.14
go test ./... # Go モジュールはリポジトリ直下に 1 つ
```
