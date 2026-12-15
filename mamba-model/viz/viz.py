"""Visualize mamba-model simulations produced by `mamba play` / `mamba sweep`.

    uv run viz.py all --events ../out/events.csv --state ../out/state.csv \
        --tracks ../out/tracks.csv --games ../out/games.csv --out ../out/figs
"""

import argparse
from pathlib import Path

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt
import pandas as pd

# Categorical slots 1-5 (fixed order) + neutral for the fallback offense.
PLAYER_COLORS = ["#257de0", "#f47230", "#00b894", "#f2a600", "#ee7fac"]
FALLBACK = "#9c9c9c"
# Sequential blue ramp for the ordered ace mamba values (light = low mamba).
SEQ_BLUE = ["#9dc8f7", "#519ced", "#2370cd", "#0e3d7e"]
TEXT, TEXT2, GRID = "#191919", "#666666", "#e5e5e5"

plt.rcParams.update({
    "axes.edgecolor": GRID, "axes.labelcolor": TEXT2, "xtick.color": TEXT2, "ytick.color": TEXT2,
    "axes.spines.top": False, "axes.spines.right": False, "axes.grid": True, "grid.color": GRID,
    "grid.linewidth": 0.8, "font.size": 10, "text.color": TEXT, "figure.dpi": 150,
})


def plot_trajectories(state: pd.DataFrame, out: Path) -> None:
    """Mental and shot accuracy of every player after each possession."""
    fig, (mt, acc) = plt.subplots(2, 1, figsize=(10, 6.5), sharex=True)
    for k, (player, d) in enumerate(state.groupby("player")):
        label = f"{player} (ace)" if k == 0 else player
        mt.plot(d.possession, d.mental, color=PLAYER_COLORS[k], lw=2, label=label)
        acc.plot(d.possession, d.accuracy, color=PLAYER_COLORS[k], lw=2)
    mt.set_ylabel("mental  mt")
    mt.set_title("Mental and shot accuracy per possession", loc="left", fontweight="bold")
    mt.legend(frameon=False, ncol=5, loc="upper left")
    acc.set_ylabel("shot accuracy  s_p(n)")
    acc.set_xlabel("possession")
    acc.yaxis.set_major_formatter(lambda v, _: f"{v:.0%}")
    fig.tight_layout()
    fig.savefig(out / "trajectories.png")
    plt.close(fig)


def plot_shooters(events: pd.DataFrame, out: Path) -> None:
    """Who took each shot (made / missed) and the score progression."""
    shots = events[events.attempts > 0]
    lanes = ["P1", "P2", "P3", "P4", "P5", "OT"]
    fig, (ax, sc) = plt.subplots(2, 1, figsize=(10, 5.5), sharex=True, height_ratios=[1.3, 1])
    for k, lane in enumerate(lanes):
        d = shots[shots["from"] == lane]
        color = PLAYER_COLORS[k] if k < 5 else FALLBACK
        made = d[d.made > 0]
        miss = d[d.made == 0]
        ax.scatter(made.possession, [k] * len(made), s=40, color=color, zorder=3)
        ax.scatter(miss.possession, [k] * len(miss), s=40, facecolors="white", edgecolors=color, linewidths=1.5, zorder=3)
        fg = f"{len(made)}/{len(d)}" if len(d) else "0/0"
        ax.text(1.01, k, fg, transform=ax.get_yaxis_transform(), va="center", fontsize=9, color=TEXT2)
    ax.set_yticks(range(len(lanes)), ["P1 (ace)", "P2", "P3", "P4", "P5", "fallback"])
    ax.invert_yaxis()
    ax.grid(axis="y", visible=False)
    ax.set_title("Shooter per possession (● made, ○ missed)", loc="left", fontweight="bold")
    sc.step(shots.possession, shots.score, where="post", color=TEXT, lw=2)
    sc.set_ylabel("points")
    sc.set_xlabel("possession")
    sc.set_xlim(0, shots.possession.max() + 1)
    fig.tight_layout()
    fig.savefig(out / "shooters.png")
    plt.close(fig)


def mamba_colors(levels) -> dict:
    """Map ordered mamba values onto the sequential ramp."""
    levels = sorted(levels)
    idx = [round(i * (len(SEQ_BLUE) - 1) / max(len(levels) - 1, 1)) for i in range(len(levels))]
    return {m: SEQ_BLUE[i] for m, i in zip(levels, idx)}


def plot_tracks(tracks: pd.DataFrame, out: Path) -> None:
    """Mean ± sd over runs per possession, one line per ace mamba (as the original ave_plot.py)."""
    colors = mamba_colors(tracks.ace_mamba.unique())
    panels = [("score", "Score"), ("ace_made", "Ace makes (cumulative)"),
              ("ace_mental", "Ace mental"), ("role_mental", "Role players' mental (mean of 4)"),
              ("ace_accuracy", "Ace shot accuracy"), ("role_accuracy", "Role players' shot accuracy")]
    fig, axes = plt.subplots(3, 2, figsize=(11, 9), sharex=True)
    for ax, (key, title) in zip(axes.flat, panels):
        for m, d in tracks.groupby("ace_mamba"):
            mean, sd = d[f"{key}_mean"], d[f"{key}_sd"]
            ax.fill_between(d.possession, mean - sd, mean + sd, color=colors[m], alpha=0.12, lw=0)
            ax.plot(d.possession, mean, color=colors[m], lw=2)
        ax.set_title(title, loc="left", fontweight="bold", fontsize=10)
        if "accuracy" in key:
            ax.yaxis.set_major_formatter(lambda v, _: f"{v:.0%}")
    for ax in axes[-1]:
        ax.set_xlabel("possession")
    handles = [plt.Line2D([], [], color=c, lw=2) for c in colors.values()]
    fig.legend(handles, [f"ace mamba {m:g}" for m in colors], frameon=False, loc="upper right", ncol=len(colors))
    fig.suptitle("Mean over runs (line) ± 1 sd (band)", x=0.02, ha="left", fontsize=9, color=TEXT2)
    fig.tight_layout(rect=(0, 0, 1, 0.96))
    fig.savefig(out / "tracks.png")
    plt.close(fig)


def style_box(bp: dict, color: str) -> None:
    for box in bp["boxes"]:
        box.set(facecolor=color + "55", edgecolor=color, linewidth=1.5)
    for key in ("whiskers", "caps"):
        for line in bp[key]:
            line.set(color=color, linewidth=1.2)
    for line in bp["medians"]:
        line.set(color=TEXT, linewidth=2)
    for f in bp["fliers"]:
        f.set(marker="o", markersize=2.5, markerfacecolor=color, markeredgecolor="none", alpha=0.4)
    for m in bp["means"]:
        m.set(marker="D", markersize=5, markerfacecolor="white", markeredgecolor=TEXT)


def plot_box(games: pd.DataFrame, out: Path) -> None:
    """Distribution over runs of the final score, ace shot share and ace mental, per ace mamba."""
    levels = sorted(games.ace_mamba.unique())
    colors = mamba_colors(levels)
    fig, axes = plt.subplots(1, 3, figsize=(12, 4.4))
    panels = [("points", "Points per game"), ("ace_share", "Ace shot share per game"),
              ("ace_mental", "Ace mental at the end")]
    for ax, (col, title) in zip(axes, panels):
        for i, m in enumerate(levels):
            bp = ax.boxplot(games[games.ace_mamba == m][col], positions=[i], widths=0.55,
                            patch_artist=True, showmeans=True)
            style_box(bp, colors[m])
        ax.set_xticks(range(len(levels)), [f"{m:g}" for m in levels])
        ax.set_xlabel("ace mamba mentality")
        ax.grid(axis="x", visible=False)
        ax.set_title(title, loc="left", fontweight="bold")
    axes[1].yaxis.set_major_formatter(lambda v, _: f"{v:.0%}")
    n = games.groupby("ace_mamba").size().iloc[0]
    fig.suptitle(f"{n} runs per box  (box: IQR, line: median, ◇: mean, whiskers: 1.5 IQR)",
                 x=0.02, ha="left", fontsize=9, color=TEXT2)
    fig.tight_layout(rect=(0, 0, 1, 0.95))
    fig.savefig(out / "box.png")
    plt.close(fig)


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("what", choices=["trajectories", "shooters", "tracks", "box", "all"])
    ap.add_argument("--events", type=Path, default=Path("../out/events.csv"))
    ap.add_argument("--state", type=Path, default=Path("../out/state.csv"))
    ap.add_argument("--tracks", type=Path, default=Path("../out/tracks.csv"), help="mean/sd per possession")
    ap.add_argument("--games", type=Path, default=Path("../out/games.csv"), help="per-game results (box)")
    ap.add_argument("--out", type=Path, default=Path("../out/figs"))
    args = ap.parse_args()
    args.out.mkdir(parents=True, exist_ok=True)
    if args.what in ("trajectories", "all"):
        plot_trajectories(pd.read_csv(args.state), args.out)
    if args.what in ("shooters", "all"):
        plot_shooters(pd.read_csv(args.events, keep_default_na=False), args.out)
    if args.what in ("tracks", "all"):
        plot_tracks(pd.read_csv(args.tracks), args.out)
    if args.what in ("box", "all"):
        plot_box(pd.read_csv(args.games), args.out)
    print(f"figures written to {args.out}")


if __name__ == "__main__":
    main()
