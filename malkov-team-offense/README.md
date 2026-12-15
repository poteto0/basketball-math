# malkov-team-offense — チームオフェンスのマルコフ連鎖モデル

先行研究: J. H. Fewell, D. Armbruster, J. Ingraham, A. Petersen, J. S. Waters,
"Basketball Teams as Strategic Networks", *PLoS ONE* 7(11): e47445 (2012).
<https://doi.org/10.1371/journal.pone.0047445>

先行研究はオフェンスを「エントリー（インバウンド/リバウンド/スティール）→ 5 ポジション間のパス → シュート・ファウル・ターンオーバー」で終わる
**状態遷移ネットワーク（マルコフ連鎖）** として表し、フロー中心性・エントロピー・クラスタリングなどのネットワーク指標でチームの戦略を比較した。
本ディレクトリはこれを **吸収マルコフ連鎖として閉形式で解析** し、さらに時間（保持時間・ショットクロック）を加えて
**1 チームのオフェンスを 1 試合分（既定 100 ポゼッション）モンテカルロシミュレーション** できるように拡張したもの。
対戦形式ではなく、各チームのオフェンスを単独で評価する。

> 注: 論文本体はこの開発環境からは取得できなかったため（ネットワーク制限）、論文の枠組み（ノード定義・指標の考え方）に沿って
> 定式化した。指標の厳密な定義は論文と細部で異なりうる（下記で本実装の定義を明示する）。

## 1. 数理モデル

### 状態空間

| 種別 | 状態 | 役割 |
|---|---|---|
| エントリー $\mathcal{E}$ | `IN` インバウンド, `RB` リバウンド, `ST` スティール | 連鎖の開始（過渡状態） |
| プレイヤー $\mathcal{P}$ | `PG`, `SG`, `SF`, `PF`, `C` | ボール保持者（過渡状態） |
| 結果 $\mathcal{A}$ | `SHOT2`, `SHOT3`, `FOUL`, `TO` | 吸収状態 |

1 本の **連鎖（chain）** は開始分布 $\pi_0$（$\mathcal{E}$ 上）から始まり、遷移行列 $P$ に従って吸収されるまで進む。
オフェンスリバウンドは同じチームの新しい連鎖（`RB` から開始）として扱う（論文と同じ単位）。
構造制約: 自己ループなし、エントリー状態へは戻らない、エントリーから直接シュートしない。

### 吸収マルコフ連鎖

過渡状態 $T=\mathcal{E}\cup\mathcal{P}$ で並べると

$$
P=\begin{pmatrix} Q & R \\ 0 & I \end{pmatrix},\qquad
N=(I-Q)^{-1},\qquad B=NR .
$$

$N_{sj}$ は状態 $s$ から出発したときの $j$ への期待訪問回数、$B_{sa}$ は結果 $a$ で終わる確率。

- **期待訪問（タッチ）数** $v_j=\sum_{s\in\mathcal{E}}\pi_0(s)N_{sj}$
- **期待パス数** $\mathbb{E}[\text{passes}]=\sum_{j\in\mathcal{P}}v_j-1$（エントリー→最初のタッチはパスに数えない）
- **結果分布** $\Pr(a)=\sum_{j\in\mathcal{P}}v_jP_{ja}$
- **期待得点（EPP: expected points per chain）**

$$
\mathrm{EPP}=\sum_{j\in\mathcal{P}} v_j\Big(P_{j,\mathrm{S2}}\,2f^{(2)}_j+P_{j,\mathrm{S3}}\,3f^{(3)}_j+P_{j,\mathrm{F}}\,2f^{(\mathrm{FT})}_j\Big)
$$

（$f$ は各選手の成功率。シューティングファウルは 2 本のフリースロー）

### ネットワーク指標

パスフロー（1 連鎖あたりの $i\to j$ の期待パス数）$F_{ij}=v_iP_{ij}$ を重み付き有向グラフとみなす。

| 指標 | 定義 |
|---|---|
| フロー中心性 | 連鎖が選手 $j$ を通過する確率 $\sum_s\pi_0(s)\,h_{sj}$、到達確率 $h_{sj}=N_{sj}/N_{jj}$ |
| 次数中心性 | in: $\sum_iF_{ij}$, out: $\sum_kF_{jk}$ |
| 選手エントロピー | $H_j=-\sum_kP_{jk}\log_2P_{jk}$（シュート・TO も含む出力分布） |
| チームエントロピー | $\sum_jv_jH_j/\sum_jv_j$（ボール移動のエントロピーレート） |
| クラスタリング | 対称化 $w_{ij}=F_{ij}+F_{ji}$ に対する Onnela の重み付きクラスタリング係数の平均 |
| アップヒル率 | パスのうち、より効率（得点/試投）の高い選手へ向かうフローの割合 |

### 推定

イベントログから遷移回数 $n_{ij}$ を数え、ディリクレ（加法）平滑化付き最尤推定

$$\hat P_{ij}=\frac{n_{ij}+\alpha}{\sum_k(n_{ik}+\alpha)}$$

（$k$ は構造的に許される遷移のみ）。成功率も同じログから推定する。実データ（プレイバイプレイ＋パス追跡）を
同じ CSV 形式にすれば、そのまま実チームの解析に使える。

### オフェンスのシミュレーション

相手チームは置かず、1 チームのオフェンスだけを $n$ ポゼッション（既定 100、4 等分して Q1–Q4）回す。

- 各ポゼッションの開始状態は $\pi_0$ からサンプル（`IN`/`RB`/`ST`）
- 保持時間 $\tau_j\sim\max(0.3,\ \mathrm{Exp}(\text{mean}=\text{hold}_j))$、エントリーの所要時間は IN 7 s / RB 4 s / ST 2.5 s
- ショットクロック 24 s（オフェンスリバウンド後 14 s）。超過は TO（`shotclock`）
- シュート成否は $f^{(2)}_j,f^{(3)}_j$、ファウルは FT 2 本。最後の試投がミスなら確率 `oreb` で同じポゼッションが
  `RB` から新しい連鎖として続き、それ以外はポゼッション終了

## 2. 使い方

ルートで `nix develop`（Go / uv / Python が入る）。

```sh
cd malkov-team-offense
go test ./...

# 閉形式解析（EPP・中心性・エントロピー等）
go run ./cmd/malkov analyze -teams configs/teams.json -json out/analysis.json
# 各チーム 2000 試合 x 100 ポゼッション、1 試合目のイベントログと全試合の結果を CSV に
go run ./cmd/malkov simulate -games 2000 -possessions 100 -log 1 -events out/events.csv -results out/games.csv
# ログから遷移行列を推定して再解析
go run ./cmd/malkov simulate -games 300 -log 300 -events out/many.csv
go run ./cmd/malkov estimate -events out/many.csv -alpha 1

# 可視化（uv）
cd viz
uv run viz.py all --events ../out/events.csv --analysis ../out/analysis.json --out ../out/figs
#   score.png          ポゼッションごとの得点推移（チームごとに独立）
#   possession.png     誰がボールを持っているか（--team, --start/--end で対象と時間窓）
#   holding_share.png  ボール保持時間のシェア
#   network.png        パスネットワーク（矢印=期待パス数, ノード=フロー中心性）
#   possession.gif     ハーフコート上のボール保持アニメーション
#   box.png            多数試合での得点・得点/連鎖のばらつき（ボックスプロット）
```

チームは `configs/teams.json` で定義する（遷移の重みは行ごとに自動で正規化）。
付属の 2 チームは対照的なスタイル:

- **Motion**: パスが全員に分散（高エントロピー・高クラスタリング）
- **Heliocentric**: PG に集中（フロー中心性 0.87、シュートの 60% が PG）

## 3. 結果例

| | EPP | パス/連鎖 | チームエントロピー | クラスタリング | 得点/100 ポゼッション (sim) | pts/chain (sim) |
|---|---|---|---|---|---|---|
| Motion | 0.997 | 1.54 | 2.84 | 0.56 | 94.4 (sd 10.8) | 0.864 |
| Heliocentric | 1.052 | 0.72 | 2.59 | 0.28 | 96.4 (sd 11.4) | 0.877 |

- 1 試合の得点の IQR は約 15 点で、2 チームの平均差（2 点）よりずっと大きい（`docs/box.png`）。
- 閉形式の EPP・パス数・フロー中心性はモンテカルロと一致（`model/model_test.go`）。
- シミュレーションの得点/連鎖は EPP より低い。差はショットクロック違反で、純粋なマルコフ連鎖には現れない
  **時間制約のコスト**。保持時間の長い Heliocentric は EPP の優位（+0.055）が時間込みでは +0.013 まで縮む。
- シミュレーションログから推定した $\hat P$ では TO 確率が真値より高く（Motion: 約 0.06 → 0.10）、推定 EPP（0.862）は
  シミュレーションの得点/連鎖（0.864）に近づく。時間制約のコストはデータ上「TO が増えた」ように見える。
- ネットワーク指標（エントロピー・クラスタリング）が高いことは、それ自体では得点効率を意味しない。
  効率は「誰が・どの結果で連鎖を終えるか」で決まる。

![box](docs/box.png)
![network](docs/network.png)
![score](docs/score.png)
![possession](docs/possession.png)
![animation](docs/possession.gif)

## 4. 構成

```
cmd/malkov/      CLI (analyze / simulate / estimate)
model/           状態・チーム定義, 吸収連鎖解析, ネットワーク指標, 推定,
                 game.Offense の実装（保持時間モデル）
configs/         チーム定義
viz/             Python (uv) 可視化
```

汎用部分はリポジトリ直下の `common/` を使う（Go モジュールはリポジトリで 1 つ）。

- `common/game`: ポゼッション・ショットクロック・得点・オフェンスリバウンドを回す汎用エンジン。モデルは
  `game.Offense`（`Entry` / `Step` / `End` / `ORebProb`）を実装するだけでよい
- `common/event`: イベントログのスキーマと出力インターフェース `event.Recorder`（CSV 実装・ストリーム読み込み）
- `common/linalg`, `common/prob`: 逆行列, サンプリング・エントロピー

## 5. 今後の拡張

- 実データ（NBA プレイバイプレイ + トラッキング）からの推定と論文のプレーオフチームとの比較
- 守備側の影響（相手チームによる $P$ の変調）、ラインナップ単位の状態
- 保持時間を状態に入れたセミマルコフ化、ショットクロック残りによる $P$ の時間依存
- EPP を最大化する遷移の最適化（パス方針の勾配 $\partial\,\mathrm{EPP}/\partial P_{ij}$）
