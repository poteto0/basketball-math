# mamba-model — マンバメンタリティとショットセレクション

元ネタ [poteto0/MambaModel](https://github.com/poteto0/MambaModel)（C++）のモデルと実験設定に合わせて移行
（Go 版 [poteto0/mamba-model](https://github.com/poteto0/mamba-model) は途中で式・設定が変わっていたため、元ネタ側を正とした）。
参考: <https://www.youtube.com/watch?v=VchfS2fvQCw>

## 背景

バスケットボールでは、ショット精度以上にショットクリエイトが重要視される。特に NBA では、得点効率を意識したオフェンスが盛んであり、
チームオフェンスのほとんどをエースが担うようなことも珍しくない。ところがエースが調子が悪い時には、そのセレクションに疑問が持たれることもある。
そういうとき、SNS 上では、「外しても打ち続けるべき」又は「少しはセレクトを減らすべき」という意見が完全に 2 分される。

特にエースの象徴として Kobe Bryant の名が上がることが多い。ショットを外しても撃ち続ける姿勢はマンバメンタリティと称えられる。

## 目的

マンバメンタリティがどうチームオフェンスに影響するのかを数理的な視点で理解することを目指す。
数理生物学的な手法で、バスケットボールにおけるショットセレクションモデルを理論上に構築し、シミュレーションを行う。

## モデル

エース 1 人（P1）とロールプレイヤー 4 人。各選手 $p$ はメンタル $mt_p\ge 0$、ショット成功率 $s_p(n)$、マンバ度 $mamba_p\in[0,1]$ を持つ。
1 ポゼッション = 1 本の 2pt シュート。

### ショット選択（Bradley–Terry）

$$
P(i)=\frac{mt_i}{OT+\sum_j mt_j},\qquad P(\text{fallback}) = \frac{OT}{OT+\sum_j mt_j}
$$

誰も選ばれない場合は成功率 `fallback_shot_percentage` のフォールバックオフェンスになる。

### 結果によるショット成功率の変化

$$
s_p(n)=s_p^{base}+\eta_p\,L(n)\,\big(acc(n)-s_p^{base}\big),\qquad
L(n)=\frac{1}{1+e^{-k(n-n_d)}},\qquad acc(n)=\frac{n_{made}(n)}{n}
$$

$n$ は試投数、初期値は $s_p(0)=s_p^{base}$。

### 結果によるメンタルの変動

$$
\Delta mt_p=\begin{cases}
+\eta\, s_p^{base} & (\text{シュートして成功})\\
-2\eta\,(1-mamba_p) & (\text{シュートして失敗})\\
+\eta\, h & (\text{シュートしていない: 回復})
\end{cases}
\qquad mt_p\leftarrow\max(mt_p,0)
$$

$mamba=1$ の選手は外してもメンタルが下がらない = 打ち続ける。

### チーム

エースは $s^{base}=0.65$、マンバ度 $mamba_{ace}$。ロールプレイヤーは $s^{base}=0.5$、マンバ度はチーム合計を 2.5 に保つよう
$\frac{2.5-mamba_{ace}}{4}$。全員 $mt(0)=1$。

| パラメータ | 記号 | default |
|---|---|---|
| `eta` | $\eta$ | 0.1 |
| `eta_p` | $\eta_p$ | 0.5 |
| `heal_rate` | $h$ | 0.05（回復は $\eta h=0.005$） |
| `logistic_offset`, `logistic_k` | $n_d, k$ | 5, 1 |
| `ot` | $OT$ | 0.5 |
| `fallback_shot_percentage` | | 0.3 |
| `ace_shot_base`, `player_shot_base` | | 0.65, 0.5 |
| `ace_mamba`, `team_mamba` | | 0.9, 2.5 |
| `initial_mental` | $mt(0)$ | 1 |

### 実験

元ネタと同じく、エースのマンバ度 $mamba_{ace}\in\{0.9, 0.7, 0.5, 0.3\}$ のそれぞれで 10000 回、100 ポゼッションを回し、
ポゼッションごとの平均 ± 標準偏差（元ネタの `Analysis/ave_plot.py`）と、試合ごとの分布（ボックスプロット）を見る。

### 実装について

- `common/game` の `game.Offense` と、結果でモデルの状態を更新する `game.Learner` を実装して汎用エンジンに載せている。
  ポゼッションごとの平均・標準偏差は `event.Recorder` として集計（`cmd/mamba` の `tracker`）。
- 元ネタは乱数を毎回 `random_device` で再シードしていたが、ここではシード付き `math/rand/v2`（再現可能、マンバ度間で共通乱数）。
- 元ネタは 0〜100 の 101 ポゼッションを回していたが、ここではリポジトリ共通の 100 ポゼッション。

## 使い方

ルートで `nix develop`。

```sh
cd mamba-model
go test ./...

# 元ネタの実験: マンバ度 0.9/0.7/0.5/0.3 x 10000 回
go run ./cmd/mamba sweep -mamba 0.9,0.7,0.5,0.3 -runs 10000 -tracks out/tracks.csv -results out/games.csv
# 1 試合（イベントログと選手状態ログ）
go run ./cmd/mamba play -mamba 0.9 -events out/events.csv -state out/state.csv

# 可視化（uv, Python 3.14）
cd viz && uv run viz.py all
#   tracks.png        ポゼッションごとの平均 ± sd（得点, エースの成功数, メンタル, 成功率）
#   box.png           試合ごとの得点・エースのシュートシェア・最終メンタルの分布
#   trajectories.png  1 試合のメンタルと成功率の推移
#   shooters.png      1 試合のシューターと成否, 得点推移
```

## 結果

| エースのマンバ度 | 得点/試合 | sd | エースのシュートシェア | エース FG% | エースの最終メンタル |
|---|---|---|---|---|---|
| 0.9 | 107.08 | 14.39 | 27.6% | 65.6% | 2.35 |
| 0.7 | 106.38 | 14.65 | 24.7% | 66.0% | 1.93 |
| 0.5 | 105.41 | 14.79 | 22.0% | 66.1% | 1.59 |
| 0.3 | 104.88 | 14.80 | 19.8% | 66.6% | 1.33 |

![tracks](docs/tracks.png)
![box](docs/box.png)

- マンバ度が高いほどエースは外してもメンタルが落ちず、シュートシェアが 20% → 28% に増える。代わりにロールプレイヤーの
  メンタルは相対的に下がる（ロールのマンバ度は $(2.5-mamba_{ace})/4$ で下がるため）。
- エースの方が成功率が高い（65% vs 50%）ので、打ち続けるほど平均得点は上がる（0.3 → 0.9 で +2.2 点、標準誤差 ≈ 0.2）。
  エースの FG% はシェアが増えてもほぼ落ちない（成功率は実績に引っ張られるだけで、疲労や対策は入っていない）。
- ただし試合ごとのばらつき（sd ≈ 14.5 点）は効果よりずっと大きく、1 試合単位では「打ち続けたから勝った/負けた」は判別できない。

1 試合の例:

![trajectories](docs/trajectories.png)
![shooters](docs/shooters.png)

## TODO

- [ ] エースの基礎成功率をロールプレイヤー以下にしたとき（＝本当に「不調」のとき）の損益分岐
- [ ] 元ネタ README の「フォールバック時のオフェンス $o_t\min(sp_i)$ とメンタル低下 $-\eta\, o_t(1-mamba)$」の導入
- [ ] 平均場近似（期待メンタルの ODE）による解析
