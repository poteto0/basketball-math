"""Visualize mamba-model simulations produced by `mamba play` / `mamba sweep`.

    uv run viz.py all --events ../out/events.csv --state ../out/state.csv --sweep ../out/sweep.csv --out ../out/figs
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


def plot_sweep(sweep: pd.DataFrame, out: Path) -> None:
    """Points per game and ace shot share against the ace's mamba mentality."""
    fig, (pts, share) = plt.subplots(1, 2, figsize=(11, 4.2))
    for k, (n, d) in enumerate(sweep.groupby("mamba_num")):
        color = PLAYER_COLORS[k]
        pts.plot(d.mamba_mental, d.points_mean, color=color, lw=2, marker="o", ms=5)
        share.plot(d.mamba_mental, d.ace_share, color=color, lw=2, marker="o", ms=5)
        for ax, y in ((pts, d.points_mean.iloc[-1]), (share, d.ace_share.iloc[-1])):
            ax.annotate(f"{n} ace{'s' if n > 1 else ''}", (1, y), xytext=(6, 0), textcoords="offset points",
                        va="center", color=TEXT, fontweight="bold")
    pts.set_title("Points per game (mean of simulated games)", loc="left", fontweight="bold")
    pts.set_ylabel("points / 100 possessions")
    share.set_title("Ace shot share", loc="left", fontweight="bold")
    share.yaxis.set_major_formatter(lambda v, _: f"{v:.0%}")
    for ax in (pts, share):
        ax.set_xlabel("ace mamba mentality")
        ax.set_xlim(0, 1.18)
    fig.tight_layout()
    fig.savefig(out / "sweep.png")
    plt.close(fig)


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("what", choices=["trajectories", "shooters", "sweep", "all"])
    ap.add_argument("--events", type=Path, default=Path("../out/events.csv"))
    ap.add_argument("--state", type=Path, default=Path("../out/state.csv"))
    ap.add_argument("--sweep", type=Path, default=Path("../out/sweep.csv"))
    ap.add_argument("--out", type=Path, default=Path("../out/figs"))
    args = ap.parse_args()
    args.out.mkdir(parents=True, exist_ok=True)
    if args.what in ("trajectories", "all"):
        plot_trajectories(pd.read_csv(args.state), args.out)
    if args.what in ("shooters", "all"):
        plot_shooters(pd.read_csv(args.events, keep_default_na=False), args.out)
    if args.what in ("sweep", "all"):
        plot_sweep(pd.read_csv(args.sweep), args.out)
    print(f"figures written to {args.out}")


if __name__ == "__main__":
    main()
