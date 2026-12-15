# basketball-math

バスケットボールの数理的手法を検討するリポジトリ。

| ディレクトリ | 内容 |
|---|---|
| [utils](utils) | 共通部分（Go）。`game`: ポゼッション単位の汎用シミュレーションエンジン（モデルは `game.Offense` を実装）, `event`: イベントログと出力インターフェース `event.Recorder`, `linalg`, `prob` |
| [malkov-team-offense](malkov-team-offense) | チームオフェンスのマルコフ連鎖モデル（Fewell et al., PLoS ONE 2012 を先行研究）。Go で解析・シミュレーション、Python (uv) で可視化 |

## 開発環境

```sh
nix develop   # go, gopls, uv, python3.13
go test ./... # Go モジュールはリポジトリ直下に 1 つ
```
