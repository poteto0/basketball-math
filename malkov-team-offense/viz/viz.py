"""Visualize Markov team-offense simulations produced by `malkov simulate/analyze`.

    uv run viz.py all --events ../out/events.csv --analysis ../out/analysis.json --out ../out/figs
"""

import argparse
import json
from pathlib import Path

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np
import pandas as pd
from matplotlib.animation import FuncAnimation, PillowWriter
from matplotlib.patches import Arc, Circle, Rectangle

PLAYERS = ["PG", "SG", "SF", "PF", "C"]
TEAM_COLORS = ["#257de0", "#f47230"]  # categorical slots 1-2 (home, away)
TEXT, TEXT2, GRID = "#191919", "#666666", "#e5e5e5"
# Half-court positions (ft, basket at origin) used for the network and animation.
COURT_POS = {"PG": (0, 27), "SG": (-19, 18), "SF": (19, 18), "PF": (-10, 7), "C": (9, 5)}

plt.rcParams.update({
    "axes.edgecolor": GRID, "axes.labelcolor": TEXT2, "xtick.color": TEXT2, "ytick.color": TEXT2,
    "axes.spines.top": False, "axes.spines.right": False, "axes.grid": True, "grid.color": GRID,
    "grid.linewidth": 0.8, "font.size": 10, "text.color": TEXT, "figure.dpi": 150,
})


def load_events(path: Path, game: int) -> pd.DataFrame:
    df = pd.read_csv(path, keep_default_na=False)
    return df[df.game == game].reset_index(drop=True)


def holder_intervals(df: pd.DataFrame) -> pd.DataFrame:
    """Rows (team, player, start, end): who holds the ball and when.

    A touch lasts until the next event of its chain (every chain ends in an outcome).
    """
    nxt = df.shift(-1)
    end = nxt.time.where((nxt.team == df.team) & (nxt.chain == df.chain))
    rows = df[df.to.isin(PLAYERS)].assign(end=end)
    return rows.rename(columns={"to": "player", "time": "start"})[["team", "player", "start", "end"]]


def plot_score(df: pd.DataFrame, teams: list[str], out: Path) -> None:
    """Cumulative points against possession number, each team's offense on its own."""
    fig, ax = plt.subplots(figsize=(10, 4.8))
    for k, team in enumerate(teams):
        d = df[df.team == team]
        per_poss = d.groupby("possession").points.sum().reindex(range(1, d.possession.max() + 1), fill_value=0)
        xs, ys = [0, *per_poss.index], [0, *per_poss.cumsum()]
        ax.step(xs, ys, where="post", color=TEAM_COLORS[k], lw=2)
        others = [df[df.team == t].score.iloc[-1] for t in teams if t != team]
        dy = 7 if all(ys[-1] >= o for o in others) else -7
        ax.annotate(f"{team} {ys[-1]}", (xs[-1], ys[-1]), xytext=(6, dy), textcoords="offset points",
                    va="center", color=TEXT, fontweight="bold")
    n = df.possession.max()
    ax.set_xticks([n * q / 4 for q in range(5)], ["0", "Q1", "Q2", "Q3", f"Q4 ({n})"])
    ax.set_xlim(0, n)
    ax.set_xlabel("possession")
    ax.set_ylabel("points")
    ax.set_title("Score progression (each offense simulated on its own)", loc="left", fontweight="bold")
    fig.tight_layout()
    fig.savefig(out / "score.png")
    plt.close(fig)


def plot_possession(df: pd.DataFrame, iv: pd.DataFrame, teams: list[str], team: str, out: Path,
                    start: float, end: float) -> None:
    color = TEAM_COLORS[teams.index(team)]
    win = iv[(iv.team == team) & (iv.end > start) & (iv.start < end)]
    fig, ax = plt.subplots(figsize=(11, 3.4))
    for y, player in enumerate(PLAYERS):
        sel = win[win.player == player]
        ax.broken_barh(list(zip(sel.start, sel.end - sel.start)), (y - 0.38, 0.76), color=color, lw=0)
    d = df[df.team == team]
    ends = d[(d.time >= start) & (d.time <= end) & ~d.to.isin(PLAYERS)]
    y = np.array([PLAYERS.index(p) for p in ends["from"]])
    kinds = np.select([ends.points > 0, ends.attempts > 0], ["scored", "missed"], "lost")
    styles = {"scored": dict(marker="o", c=TEXT), "missed": dict(marker="x", c=TEXT),
              "lost": dict(marker="s", c="white", edgecolors=TEXT)}
    for kind, style in styles.items():
        m = kinds == kind
        ax.scatter(ends.time[m], y[m], s=36, linewidths=1.2, zorder=3, **style)
    for t in d.time[d.chain != d.chain.shift()]:  # chain starts
        if start <= t <= end:
            ax.axvline(t, color=GRID, lw=0.8, zorder=0)
    ax.set_yticks(range(len(PLAYERS)), PLAYERS)
    ax.invert_yaxis()
    ax.set_xlim(start, end)
    ax.set_xlabel("offensive time [s]   ●: scored  ×: missed  □: turnover")
    ax.grid(visible=False)
    ax.set_title(f"{team}: who has the ball ({start:.0f}–{end:.0f} s)", loc="left", fontweight="bold")
    fig.tight_layout()
    fig.savefig(out / "possession.png")
    plt.close(fig)

    # Share of ball-holding time per player over the whole game, per team.
    share = iv.assign(d=iv.end - iv.start).groupby(["team", "player"]).d.sum()
    fig, ax = plt.subplots(figsize=(7, 3.6))
    width = 0.8 / len(teams)
    for k, tm in enumerate(teams):
        vals = [share.get((tm, p), 0) / share[tm].sum() for p in PLAYERS]
        xs = [i + (k - (len(teams) - 1) / 2) * width for i in range(len(PLAYERS))]
        ax.bar(xs, vals, width - 0.02, color=TEAM_COLORS[k], label=tm)
        for x, v in zip(xs, vals):
            ax.text(x, v + 0.01, f"{v:.0%}", ha="center", fontsize=8, color=TEXT2)
    ax.set_xticks(range(len(PLAYERS)), PLAYERS)
    ax.yaxis.set_major_formatter(lambda v, _: f"{v:.0%}")
    ax.grid(axis="x", visible=False)
    ax.legend(frameon=False)
    ax.set_title("Share of ball-holding time", loc="left", fontweight="bold")
    fig.tight_layout()
    fig.savefig(out / "holding_share.png")
    plt.close(fig)


def style_box(bp: dict, color: str) -> None:
    for box in bp["boxes"]:
        box.set(facecolor=color + "40", edgecolor=color, linewidth=1.5)
    for key in ("whiskers", "caps"):
        for line in bp[key]:
            line.set(color=color, linewidth=1.2)
    for line in bp["medians"]:
        line.set(color=TEXT, linewidth=2)
    for f in bp["fliers"]:
        f.set(marker="o", markersize=3, markerfacecolor=color, markeredgecolor="none", alpha=0.5)
    for m in bp["means"]:
        m.set(marker="D", markersize=5, markerfacecolor="white", markeredgecolor=TEXT)


def plot_box(games: pd.DataFrame, out: Path) -> None:
    """Spread over many simulated games: points per game and points per chain, per team."""
    teams = list(dict.fromkeys(games.team))
    games = games.assign(ppc=games.points / games.chains)
    fig, axes = plt.subplots(1, 2, figsize=(10, 4.4))
    for ax, col, title in ((axes[0], "points", "Points per game"), (axes[1], "ppc", "Points per chain")):
        for k, team in enumerate(teams):
            bp = ax.boxplot(games[games.team == team][col], positions=[k], widths=0.5, patch_artist=True,
                            showmeans=True)
            style_box(bp, TEAM_COLORS[k % len(TEAM_COLORS)])
        ax.set_xticks(range(len(teams)), teams)
        ax.grid(axis="x", visible=False)
        ax.set_title(title, loc="left", fontweight="bold")
    n = games.groupby("team").size().iloc[0]
    fig.suptitle(f"{n} simulated games per team  (box: IQR, line: median, ◇: mean, whiskers: 1.5 IQR)",
                 x=0.02, ha="left", fontsize=9, color=TEXT2)
    fig.tight_layout(rect=(0, 0, 1, 0.95))
    fig.savefig(out / "box.png")
    plt.close(fig)


def draw_half_court(ax) -> None:
    kw = dict(color="#bbbbbb", lw=1, fill=False)
    ax.add_patch(Rectangle((-25, -5), 50, 47, **kw))
    ax.add_patch(Rectangle((-8, -5), 16, 19, **kw))
    ax.add_patch(Circle((0, 0), 0.75, **kw))
    ax.add_patch(Arc((0, 0), 47.5, 47.5, theta1=22, theta2=158, color="#bbbbbb", lw=1))
    ax.plot([-22, -22], [-5, 9], [22, 22], [-5, 9], color="#bbbbbb", lw=1)
    ax.set_xlim(-26, 26)
    ax.set_ylim(-6, 43)
    ax.set_aspect("equal")
    ax.axis("off")


def plot_network(analysis: list[dict], out: Path) -> None:
    fig, axes = plt.subplots(1, len(analysis), figsize=(6 * len(analysis), 6))
    for k, (ax, a) in enumerate(zip(axes, analysis)):
        draw_half_court(ax)
        color = TEAM_COLORS[k % len(TEAM_COLORS)]
        flow = a["flow"]
        fmax = max(max(r) for r in flow)
        for i, pi in enumerate(PLAYERS):
            for j, pj in enumerate(PLAYERS):
                f = flow[i][j]
                if f < 0.01:
                    continue
                (x0, y0), (x1, y1) = COURT_POS[pi], COURT_POS[pj]
                ax.annotate("", (x1, y1), (x0, y0), arrowprops=dict(
                    arrowstyle="-|>", color=color, lw=0.5 + 6 * f / fmax, alpha=0.35 + 0.5 * f / fmax,
                    shrinkA=16, shrinkB=16, connectionstyle="arc3,rad=0.15", mutation_scale=10))
        for p in a["players"]:
            x, y = COURT_POS[p["name"]]
            ax.scatter(x, y, s=500 + 2500 * p["flow_centrality"], color=color, ec="white", lw=2, zorder=3)
            ax.text(x, y, p["name"], ha="center", va="center", color="white", fontweight="bold", zorder=4)
            ax.text(x, y - 5, f"flow {p['flow_centrality']:.2f}  shots {p['shot_share']:.0%}",
                    ha="center", va="top", fontsize=8, color=TEXT2, zorder=4,
                    bbox=dict(boxstyle="round,pad=0.2", fc="white", ec="none", alpha=0.85))
        ax.set_title(f"{a['team']}\nEPP {a['epp']:.3f}  passes {a['passes']:.2f}  "
                     f"entropy {a['team_entropy']:.2f}  clustering {a['clustering']:.2f}",
                     fontsize=10, color=TEXT)
    fig.suptitle("Pass network (arrow width = expected passes per chain, node size = flow centrality)",
                 x=0.02, ha="left", fontweight="bold")
    fig.tight_layout(rect=(0, 0, 1, 0.95))
    fig.savefig(out / "network.png")
    plt.close(fig)


def animate(df: pd.DataFrame, iv: pd.DataFrame, teams: list[str], team: str, out: Path,
            start: float, end: float, fps: int, step: float) -> None:
    color = TEAM_COLORS[teams.index(team)]
    d = df[df.team == team]
    iv = iv[iv.team == team]
    fig, ax = plt.subplots(figsize=(6, 6.4))
    draw_half_court(ax)
    for p in PLAYERS:
        x, y = COURT_POS[p]
        ax.scatter(x, y, s=650, color=color, ec="white", lw=2, zorder=3)
        ax.text(x, y, p, ha="center", va="center", color="white", fontweight="bold", zorder=4)
    ball = ax.scatter([], [], s=140, color="#c8641e", ec=TEXT, lw=1, zorder=5)
    board = ax.text(0, 41, "", ha="center", va="center", fontsize=12, fontweight="bold")
    note = ax.text(0, -5.5, "", ha="center", va="top", fontsize=10, color=TEXT2)
    n = d.possession.max()

    def frame(t: float):
        cur = iv[(iv.start <= t) & (iv.end > t)]
        ev = d[d.time <= t].tail(1)
        score, poss = (int(ev.score.iloc[0]), int(ev.possession.iloc[0])) if len(ev) else (0, 1)
        board.set_text(f"{team} {score} pts    possession {poss}/{n}")
        if len(cur):
            x, y = COURT_POS[cur.player.iloc[0]]
            ball.set_offsets([[x + 2.4, y + 2.4]])
            note.set_text(f"{cur.player.iloc[0]} has the ball")
        else:
            ball.set_offsets([[0, 34]])
            if len(ev):
                e = ev.iloc[0]
                result = e.note or (f"{e.made}/{e.attempts}" if e.attempts else "")
                note.set_text(f"{e.to} {result}".strip())
            else:
                note.set_text("start")
        return [ball, board, note]

    anim = FuncAnimation(fig, frame, frames=np.arange(start, end, step), blit=False)
    anim.save(out / "possession.gif", writer=PillowWriter(fps=fps), dpi=80)
    plt.close(fig)


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("what", choices=["score", "possession", "network", "animate", "box", "all"])
    ap.add_argument("--games", type=Path, default=Path("../out/games.csv"), help="per-game results (box)")
    ap.add_argument("--events", type=Path, default=Path("../out/events.csv"))
    ap.add_argument("--analysis", type=Path, default=Path("../out/analysis.json"))
    ap.add_argument("--out", type=Path, default=Path("../out/figs"))
    ap.add_argument("--game", type=int, default=1)
    ap.add_argument("--team", help="team for possession/animate (default: first in the log)")
    ap.add_argument("--start", type=float, default=0, help="window start [s] for possession/animate")
    ap.add_argument("--end", type=float, default=180, help="window end [s] for possession/animate")
    ap.add_argument("--fps", type=int, default=8)
    ap.add_argument("--step", type=float, default=0.5, help="game seconds per animation frame")
    args = ap.parse_args()
    args.out.mkdir(parents=True, exist_ok=True)

    if args.what in ("box", "all"):
        plot_box(pd.read_csv(args.games), args.out)
    if args.what not in ("network", "box"):
        df = load_events(args.events, args.game)
        teams = list(dict.fromkeys(df.team))
        team = args.team or teams[0]
        iv = holder_intervals(df)
    if args.what in ("score", "all"):
        plot_score(df, teams, args.out)
    if args.what in ("possession", "all"):
        plot_possession(df, iv, teams, team, args.out, args.start, args.end)
    if args.what in ("network", "all"):
        plot_network(json.loads(args.analysis.read_text()), args.out)
    if args.what in ("animate", "all"):
        animate(df, iv, teams, team, args.out, args.start, args.end, args.fps, args.step)
    print(f"figures written to {args.out}")


if __name__ == "__main__":
    main()
