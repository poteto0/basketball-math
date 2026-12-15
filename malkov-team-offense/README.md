# malkov-team-offense — チームオフェンスのマルコフ連鎖モデル

先行研究: J. H. Fewell, D. Armbruster, J. Ingraham, A. Petersen, J. S. Waters,
"Basketball Teams as Strategic Networks", *PLoS ONE* 7(11): e47445 (2012).
<https://doi.org/10.1371/journal.pone.0047445>

先行研究はオフェンスを「エントリー（インバウンド/リバウンド/スティール）→ 5 ポジション間のパス → シュート・ファウル・ターンオーバー」で終わる
**状態遷移ネットワーク（マルコフ連鎖）** として表し、フロー中心性・エントロピー・クラスタリングなどのネットワーク指標でチームの戦略を比較した。
本ディレクトリはこれを **吸収マルコフ連鎖として閉形式で解析** し、さらに時間（保持時間・ショットクロック・ゲームクロック）を加えて
**試合全体をモンテカルロシミュレーション** できるように拡張したもの。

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

### 試合シミュレーション

連鎖に時間を与えて 48 分（同点なら 5 分の OT）を回す。

- 保持時間 $\tau_j\sim\max(0.3,\ \mathrm{Exp}(\text{mean}=\text{hold}_j))$、エントリーの所要時間は IN 7 s / RB 4 s / ST 2.5 s
- ショットクロック 24 s（オフェンスリバウンド後 14 s）。超過は TO（`shotclock`）
- シュート成否は $f^{(2)}_j,f^{(3)}_j$、ファウルは FT 2 本。成功→相手 `IN`、ミス→確率 `oreb` で自チーム `RB`、それ以外は相手 `RB`、TO→相手 `ST`

## 2. 使い方

ルートで `nix develop`（Go / uv / Python が入る）。

```sh
cd malkov-team-offense
go test ./...

# 閉形式解析（EPP・中心性・エントロピー等）
go run ./cmd/malkov analyze -teams configs/teams.json -json out/analysis.json
# 2000 試合シミュレーション、1 試合目のイベントログを CSV に
go run ./cmd/malkov simulate -games 2000 -log 1 -events out/events.csv
# ログから遷移行列を推定して再解析
go run ./cmd/malkov simulate -games 300 -log 300 -events out/many.csv
go run ./cmd/malkov estimate -events out/many.csv -alpha 1

# 可視化（uv）
cd viz
uv run viz.py all --events ../out/events.csv --analysis ../out/analysis.json --out ../out/figs
#   score.png          得点推移とリード
#   possession.png     誰がボールを持っているか（--start/--end で時間窓）
#   holding_share.png  ボール保持時間のシェア
#   network.png        パスネットワーク（矢印=期待パス数, ノード=フロー中心性）
#   possession.gif     ハーフコート上のボール保持アニメーション
```

チームは `configs/teams.json` で定義する（遷移の重みは行ごとに自動で正規化）。
付属の 2 チームは対照的なスタイル:

- **Motion**: パスが全員に分散（高エントロピー・高クラスタリング）
- **Heliocentric**: PG に集中（フロー中心性 0.87、シュートの 60% が PG）

## 3. 結果例

| | EPP | パス/連鎖 | チームエントロピー | クラスタリング | 勝率 (2000 試合) | pts/chain (sim) |
|---|---|---|---|---|---|---|
| Motion | 0.997 | 1.54 | 2.84 | 0.56 | 45.6% | 0.857 |
| Heliocentric | 1.052 | 0.72 | 2.59 | 0.28 | 54.4% | 0.870 |

- 閉形式の EPP・パス数・フロー中心性はモンテカルロと一致（`model/model_test.go`）。
- 試合シミュレーションの得点/連鎖は EPP より低い。差はショットクロック違反とピリオド終了による打ち切りで、
  純粋なマルコフ連鎖には現れない **時間制約のコスト**。保持時間の長い Heliocentric は EPP の優位（+0.055）が
  時間込みでは +0.013 まで縮む。
- 試合ログから推定した $\hat P$ では TO 確率が真値より高く（Motion: 約 0.06 → 0.10）、推定 EPP（0.874）は
  シミュレーションの得点/連鎖（0.857）に近づく。時間制約のコストはデータ上「TO が増えた」ように見える。
- ネットワーク指標（エントロピー・クラスタリング）が高いことは、それ自体では得点効率を意味しない。
  効率は「誰が・どの結果で連鎖を終えるか」で決まる。

![network](docs/network.png)
![score](docs/score.png)
![possession](docs/possession.png)
![animation](docs/possession.gif)

## 4. 構成

```
cmd/malkov/      CLI (analyze / simulate / estimate)
model/           状態・チーム定義, 吸収連鎖解析, ネットワーク指標, 推定
sim/             時間付き試合シミュレーション, イベント CSV 入出力
configs/         チーム定義
viz/             Python (uv) 可視化
```

## 5. 今後の拡張

- 実データ（NBA プレイバイプレイ + トラッキング）からの推定と論文のプレーオフチームとの比較
- 守備側の影響（相手チームによる $P$ の変調）、ラインナップ単位の状態
- 保持時間を状態に入れたセミマルコフ化、ショットクロック残りによる $P$ の時間依存
- EPP を最大化する遷移の最適化（パス方針の勾配 $\partial\,\mathrm{EPP}/\partial P_{ij}$）
