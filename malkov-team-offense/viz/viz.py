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
PERIOD, OVERTIME = 720, 300  # must match sim/game.go

plt.rcParams.update({
    "axes.edgecolor": GRID, "axes.labelcolor": TEXT2, "xtick.color": TEXT2, "ytick.color": TEXT2,
    "axes.spines.top": False, "axes.spines.right": False, "axes.grid": True, "grid.color": GRID,
    "grid.linewidth": 0.8, "font.size": 10, "text.color": TEXT, "figure.dpi": 150,
})


def load_events(path: Path, game: int) -> tuple[pd.DataFrame, list[str]]:
    df = pd.read_csv(path, keep_default_na=False)
    df = df[df.game == game].reset_index(drop=True)
    teams = [df.team[df.side == side].iloc[0] for side in ("home", "away")]
    return df, teams


def period_start(period: int) -> float:
    return PERIOD * min(period - 1, 4) + OVERTIME * max(period - 5, 0)


def period_name(period: int) -> str:
    return f"Q{period}" if period <= 4 else f"OT{period - 4}"


def holder_intervals(df: pd.DataFrame) -> pd.DataFrame:
    """Rows (team, player, start, end): who holds the ball and when.

    A touch lasts until the next event of its chain; a chain cut by the buzzer
    has no next event, so its last touch lasts until the period ends.
    """
    same_chain = df.chain.shift(-1) == df.chain
    period_end = (df.period + 1).map(period_start)
    end = df.time.shift(-1).where(same_chain, period_end)
    rows = df[df.to.isin(PLAYERS)].assign(end=end)
    return rows.rename(columns={"to": "player", "time": "start"})[["team", "player", "start", "end"]]


def period_ticks(ax, df: pd.DataFrame) -> None:
    periods = range(1, df.period.max() + 1)
    ax.set_xticks([period_start(p) for p in periods], [period_name(p) for p in periods], ha="left")
    ax.set_xlim(0, period_start(df.period.max() + 1))


def plot_score(df: pd.DataFrame, teams: list[str], out: Path) -> None:
    scoring = df[df.points > 0]
    end = period_start(df.period.max() + 1)
    fig, (ax, lead) = plt.subplots(2, 1, figsize=(10, 6), sharex=True, height_ratios=[2, 1])
    finals = [int(df.score_home.iloc[-1]), int(df.score_away.iloc[-1])]
    for k, team in enumerate(teams):
        col = f"score_{'home' if k == 0 else 'away'}"
        ax.step([0, *scoring.time, end], [0, *scoring[col], finals[k]], where="post", color=TEAM_COLORS[k], lw=2)
        # Leader's label above, trailer's below, so close finals never collide.
        dy = 7 if finals[k] >= finals[1 - k] else -7
        ax.annotate(f"{team} {finals[k]}", (end, finals[k]), xytext=(6, dy), textcoords="offset points",
                    va="center", color=TEXT, fontweight="bold")
    ax.set_ylabel("points")
    ax.set_title("Score progression", loc="left", fontweight="bold")

    diff = (scoring.score_home - scoring.score_away).to_numpy()
    xs = np.array([0, *scoring.time, end])
    ys = np.array([0, *diff, finals[0] - finals[1]])
    lead.step(xs, ys, where="post", color=TEXT2, lw=1.5)
    for color, mask in ((TEAM_COLORS[0], ys >= 0), (TEAM_COLORS[1], ys <= 0)):
        lead.fill_between(xs, ys, step="post", where=mask, color=color, alpha=0.25, lw=0)
    lead.axhline(0, color=TEXT2, lw=0.8)
    lead.set_ylabel(f"lead (+{teams[0]} / −{teams[1]})")
    period_ticks(lead, df)
    fig.tight_layout()
    fig.savefig(out / "score.png")
    plt.close(fig)


def plot_possession(df: pd.DataFrame, iv: pd.DataFrame, teams: list[str], out: Path, start: float, end: float) -> None:
    win = iv[(iv.end > start) & (iv.start < end)]
    lanes = [(t, p) for t in teams for p in PLAYERS]
    fig, ax = plt.subplots(figsize=(11, 4.8))
    for y, (team, player) in enumerate(lanes):
        sel = win[(win.team == team) & (win.player == player)]
        ax.broken_barh(list(zip(sel.start, sel.end - sel.start)), (y - 0.38, 0.76),
                       color=TEAM_COLORS[teams.index(team)], lw=0)
    ends = df[(df.time >= start) & (df.time <= end) & ~df.to.isin(PLAYERS)]
    y = [lanes.index(k) for k in zip(ends.team, ends["from"])]
    kinds = np.select([ends.points > 0, ends.attempts > 0], ["scored", "missed"], "lost")
    styles = {"scored": dict(marker="o", c=TEXT), "missed": dict(marker="x", c=TEXT),
              "lost": dict(marker="s", c="white", edgecolors=TEXT)}
    for kind, style in styles.items():
        m = kinds == kind
        ax.scatter(ends.time[m], np.array(y)[m], s=36, linewidths=1.2, zorder=3, **style)
    ax.set_yticks(range(len(lanes)), [f"{t} {p}" for t, p in lanes])
    ax.invert_yaxis()
    ax.set_xlim(start, end)
    ax.set_xlabel("game time [s]   ●: scored  ×: missed  □: turnover / empty trip")
    ax.grid(axis="y", visible=False)
    ax.set_title(f"Who has the ball ({start:.0f}–{end:.0f} s)", loc="left", fontweight="bold")
    fig.tight_layout()
    fig.savefig(out / "possession.png")
    plt.close(fig)

    # Share of ball-holding time per player over the whole game.
    share = iv.assign(d=iv.end - iv.start).groupby(["team", "player"]).d.sum()
    fig, ax = plt.subplots(figsize=(7, 3.6))
    width = 0.38
    for k, team in enumerate(teams):
        vals = [share.get((team, p), 0) / share[team].sum() for p in PLAYERS]
        xs = [i + (k - 0.5) * (width + 0.02) for i in range(len(PLAYERS))]
        ax.bar(xs, vals, width, color=TEAM_COLORS[k], label=team)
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


def animate(df: pd.DataFrame, iv: pd.DataFrame, teams: list[str], out: Path,
            start: float, end: float, fps: int, step: float) -> None:
    fig, ax = plt.subplots(figsize=(6, 6.4))
    draw_half_court(ax)
    dots = {}
    for k, team in enumerate(teams):
        for p in PLAYERS:
            x, y = COURT_POS[p]
            dots[team, p] = ax.scatter(x, y, s=650, color=TEAM_COLORS[k], ec="white", lw=2, zorder=3)
            ax.text(x, y, p, ha="center", va="center", color="white", fontweight="bold", zorder=4)
    ball = ax.scatter([], [], s=140, color="#c8641e", ec=TEXT, lw=1, zorder=5)
    board = ax.text(0, 41, "", ha="center", va="center", fontsize=12, fontweight="bold")
    note = ax.text(0, -5.5, "", ha="center", va="top", fontsize=10, color=TEXT2)
    times = np.arange(start, end, step)
    starts = np.array([period_start(p) for p in range(1, df.period.max() + 2)])

    def frame(t: float):
        cur = iv[(iv.start <= t) & (iv.end > t)]
        ev = df[df.time <= t].tail(1)
        h, a = (int(ev.score_home.iloc[0]), int(ev.score_away.iloc[0])) if len(ev) else (0, 0)
        p = int(np.searchsorted(starts, t, side="right"))
        clock = starts[p] - t
        board.set_text(f"{teams[0]} {h} – {a} {teams[1]}    {period_name(p)} {int(clock // 60)}:{int(clock % 60):02d}")
        if len(cur):
            team, player = cur.team.iloc[0], cur.player.iloc[0]
            # The offense is drawn on court, the other team is greyed out.
            for (tm, p), d in dots.items():
                d.set_alpha(1 if tm == team else 0.08)
            x, y = COURT_POS[player]
            ball.set_offsets([[x + 2.4, y + 2.4]])
            note.set_text(f"{team}: {player} has the ball")
        else:
            ball.set_offsets([[0, 34]])
            if len(ev):
                e = ev.iloc[0]
                result = e.note or (f"{e.made}/{e.attempts}" if e.attempts else "")
                note.set_text(f"{e.team}: {e.to} {result}".strip())
            else:
                note.set_text("tip-off")
        return [ball, board, note, *dots.values()]

    anim = FuncAnimation(fig, frame, frames=times, blit=False)
    anim.save(out / "possession.gif", writer=PillowWriter(fps=fps), dpi=80)
    plt.close(fig)


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("what", choices=["score", "possession", "network", "animate", "all"])
    ap.add_argument("--events", type=Path, default=Path("../out/events.csv"))
    ap.add_argument("--analysis", type=Path, default=Path("../out/analysis.json"))
    ap.add_argument("--out", type=Path, default=Path("../out/figs"))
    ap.add_argument("--game", type=int, default=1)
    ap.add_argument("--start", type=float, default=0, help="window start [s] for possession/animate")
    ap.add_argument("--end", type=float, default=180, help="window end [s] for possession/animate")
    ap.add_argument("--fps", type=int, default=8)
    ap.add_argument("--step", type=float, default=0.5, help="game seconds per animation frame")
    args = ap.parse_args()
    args.out.mkdir(parents=True, exist_ok=True)

    if args.what != "network":
        df, teams = load_events(args.events, args.game)
        iv = holder_intervals(df)
    if args.what in ("score", "all"):
        plot_score(df, teams, args.out)
    if args.what in ("possession", "all"):
        plot_possession(df, iv, teams, args.out, args.start, args.end)
    if args.what in ("network", "all"):
        plot_network(json.loads(args.analysis.read_text()), args.out)
    if args.what in ("animate", "all"):
        animate(df, iv, teams, args.out, args.start, args.end, args.fps, args.step)
    print(f"figures written to {args.out}")


if __name__ == "__main__":
    main()
