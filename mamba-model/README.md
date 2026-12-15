# mamba-model — マンバメンタリティとショットセレクション

[poteto0/mamba-model](https://github.com/poteto0/mamba-model) からの移行。参考: <https://www.youtube.com/watch?v=VchfS2fvQCw>

## 背景

バスケットボールでは、ショット精度以上にショットクリエイトが重要視される。特に NBA では、得点効率を意識したオフェンスが盛んであり、
チームオフェンスのほとんどをエースが担うようなことも珍しくない。ところがエースが調子が悪い時には、そのセレクションに疑問が持たれることもある。
そういうとき、SNS 上では、「外しても打ち続けるべき」又は「少しはセレクトを減らすべき」という意見が完全に 2 分される。

特にエースの象徴として Kobe Bryant の名が上がることが多い。ショットを外しても撃ち続ける姿勢はマンバメンタリティと称えられる。

## 目的

マンバメンタリティがどうチームオフェンスに影響するのかを数理的な視点で理解することを目指す。
数理生物学的な手法で、バスケットボールにおけるショットセレクションモデルを理論上に構築し、シミュレーションを行う。

## モデル

5 人の選手 $p$ はメンタル $mt_p\ge 0$、ショット成功率 $s_p(n)$、マンバ度 $mamba_p\in[0,1]$ を持つ。1 ポゼッション = 1 本の 2pt シュート。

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

$n$ は試投数。初期値は $s_p(0)=s_p^{base}$。

### 結果によるメンタルの変動

$$
\Delta mt_p=\begin{cases}
+\eta\, s_p^{base} & (\text{シュートして成功})\\
-2\eta\,(1-mamba_p) & (\text{シュートして失敗})\\
+h & (\text{シュートしていない: 回復})
\end{cases}
\qquad mt_p\leftarrow\max(mt_p,0)
$$

$mamba=1$ の選手は外してもメンタルが下がらない = 打ち続ける。

### チーム生成

先頭の `mamba_num` 人がエース（$s^{base}$ = `mamba_shot_percentage`, $mamba$ = `mamba_mental`）。
残りの選手のマンバ度はチーム平均が 0.5 になるように $\frac{2.5-\text{num}\cdot mamba}{5-\text{num}}$ とする。

| パラメータ | 記号 | sample |
|---|---|---|
| `mental_coefficient` | $\eta$ | 0.1 |
| `heal_rate` | $h$ | 0.05 |
| `shot_accuracy_rate` | $\eta_p$ | 0.5 |
| `logistic_k`, `logistic_x0` | $k, n_d$ | 1, 5 |
| `ot` | $OT$ | 0.5 |

### 元実装からの変更点

- **汎用エンジンに載せた**: `common/game` の `game.Offense` と、結果でモデルの状態を更新する `game.Learner` を実装。
  ログは `common/event` の共通形式（`event.Recorder`）で、プレイヤー状態のログも Recorder として合成している（`event.Multi`）。
- **初期成功率**: 元実装では初回シュートまで成功率が 0 だった（各選手の初シュートが必ず外れる）。$s_p^{base}$ から始めるよう修正。
- **ロジスティック**: 元実装は `Logistic` の引数順が入れ替わっており、実効的に $k=1, n_d=5$ だった（README の式とも一致）。
  sample 設定はその実効値を明示的に持つ。
- **乱数**: `crypto/rand` → シード付き `math/rand/v2`（再現可能、スイープでは共通乱数）。
- 依存ライブラリ（go-json, tslice）は不要になったので外した。

## 使い方

ルートで `nix develop`。

```sh
cd mamba-model
go test ./...

# 1 試合（100 ポゼッション）: イベントログと選手状態ログ
go run ./cmd/mamba play -config configs/sample.json -events out/events.csv -state out/state.csv
# エースのマンバ度 0..1 x エース人数のスイープ（集計 + 試合ごとの結果）
go run ./cmd/mamba sweep -games 1000 -num 1,2 -out out/sweep.csv -results out/sweep_games.csv

# 可視化（uv, Python 3.14）
cd viz && uv run viz.py all
#   trajectories.png  メンタルと成功率の推移
#   shooters.png      ポゼッションごとのシューターと成否, 得点推移
#   sweep.png         マンバ度と得点・エースのシュートシェア（平均）
#   sweep_box.png     同じく試合ごとのばらつき（ボックスプロット）
```

## 結果例

![trajectories](docs/trajectories.png)
![shooters](docs/shooters.png)
![sweep](docs/sweep.png)
![sweep box](docs/sweep_box.png)

- エースのマンバ度を 0 → 1 にすると、エースのシュートシェアは 17% → 23%（エース 2 人なら 34% → 44%）に増え、
  得点は 102.5 → 103.8（2 人: 107.8 → 110.9）/100 ポゼッションと緩やかに上がる（標準誤差 ≈ 0.45）。
  この設定ではエースの方が成功率が高い（65% vs 50%）ので、「外しても打ち続ける」ことは損になっていない。
- ただし試合ごとのばらつき（得点の IQR ≈ 20 点）はマンバ度の効果（1〜3 点）よりはるかに大きい。
  1 試合単位で「打ち続けたから勝った/負けた」を判断するのはほぼ不可能で、効果は多数試合の平均にしか現れない。
- 回復 $h$ が毎ポゼッション全員に入るため、メンタルは全体としてほぼ線形に増え、選択確率の差は試合が進むほど小さくなる。
  ミスによる低下（$2\eta(1-mamba)$）はロールプレイヤーで 0.12 程度で、回復 2〜3 ポゼッション分にすぎない。

## TODO

- [ ] エースの基礎成功率をロールプレイヤー以下にしたとき（＝本当に「不調」のとき）の損益分岐
- [ ] README 元版の「フォールバック時のメンタル低下 $-\eta\, o_t(1-mamba)$」の導入
- [ ] 平均場近似（期待メンタルの ODE）による解析
