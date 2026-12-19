import csv
import statistics
from collections import defaultdict
import matplotlib.pyplot as plt

# 1. Legge i dati da risultati.csv
dati = defaultdict(list)
with open("risultati.csv", newline="", encoding="utf-8") as f:
    for r in csv.DictReader(f):
        chiave = (r["strategia"], int(r["n"]))
        dati[chiave].append((float(r["round_50"]), float(r["round_100"]), int(r["rpcs"])))

def media(strat, n, idx):
    return statistics.mean(x[idx] for x in dati[(strat, n)])

strategie = ["push", "pull", "push-pull"]
etichette = {"push": "Push", "pull": "Pull", "push-pull": "Push-Pull"}
colori = {"push": "#d62728", "pull": "#1f77b4", "push-pull": "#2ca02c"}
marker = {"push": "o", "pull": "s", "push-pull": "^"}
n_vals = [8, 16, 32]

fig, axes = plt.subplots(1, 3, figsize=(13.5, 4.2))

# --- Grafico 1: Round medi alla convergenza (100%) ---
ax = axes[0]
for s in strategie:
    y = [media(s, n, 1) for n in n_vals]
    ax.plot(n_vals, y, marker=marker[s], linewidth=2, color=colori[s], label=etichette[s])
    for x_v, y_v in zip(n_vals, y):
        ax.annotate(f"{y_v:.1f}", (x_v, y_v), textcoords="offset points", xytext=(0, 6), ha="center", fontsize=8)
ax.set_title("Round medi alla convergenza (100%)")
ax.set_xlabel("Numero di nodi (N)")
ax.set_ylabel("Round medi (tempo / T)")
ax.set_xticks(n_vals)
ax.set_ylim(0, 11)
ax.grid(True, linestyle="--", alpha=0.4)
ax.legend()

# --- Grafico 2: RPC medie fino alla convergenza (barre affiancate) ---
ax = axes[1]
larghezza = 0.25
x_base = range(len(n_vals))
for idx, s in enumerate(strategie):
    y = [media(s, n, 2) for n in n_vals]
    pos = [x + (idx - 1) * larghezza for x in x_base]
    bars = ax.bar(pos, y, width=larghezza, color=colori[s], label=etichette[s])
    for bar, y_v in zip(bars, y):
        ax.text(bar.get_x() + bar.get_width() / 2, y_v + 2, f"{y_v:.0f}", ha="center", va="bottom", fontsize=8)
ax.set_title("RPC medie fino alla convergenza")
ax.set_xlabel("Numero di nodi (N)")
ax.set_ylabel("Numero totale di RPC")
ax.set_xticks(list(x_base))
ax.set_xticklabels([str(n) for n in n_vals])
ax.set_ylim(0, 145)
ax.grid(True, axis="y", linestyle="--", alpha=0.4)
ax.legend()

# --- Grafico 3: Fase iniziale (0-50%) vs coda finale (50-100%) su N=32 ---
ax = axes[2]
prima_meta = [media(s, 32, 0) for s in strategie]
coda_finale = [media(s, 32, 1) - media(s, 32, 0) for s in strategie]
x_pos = range(len(strategie))

ax.bar(x_pos, prima_meta, width=0.55, color="#4c78a8", label="Inizio (0% → 50%)")
ax.bar(x_pos, coda_finale, width=0.55, bottom=prima_meta, color="#f58518", label="Coda finale (50% → 100%)")
for i, (p1, p2) in enumerate(zip(prima_meta, coda_finale)):
    ax.text(i, p1 / 2, f"{p1:.2f}", ha="center", va="center", color="white", fontweight="bold", fontsize=9)
    ax.text(i, p1 + p2 / 2, f"{p2:.2f}", ha="center", va="center", color="white", fontweight="bold", fontsize=9)

ax.set_title("Inizio vs coda finale (N = 32)")
ax.set_xticks(list(x_pos))
ax.set_xticklabels([etichette[s] for s in strategie])
ax.set_ylabel("Round medi")
ax.set_ylim(0, 11)
ax.grid(True, axis="y", linestyle="--", alpha=0.4)
ax.legend()

plt.tight_layout()
plt.savefig("grafici_report.png", dpi=300)
print("Salvato grafici_report.png")