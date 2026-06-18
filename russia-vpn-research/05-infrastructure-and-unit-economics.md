# 05 — Infrastructure & Unit Economics

> **Confidence caveat.** The hosting-price subagents were throttled, so figures below are **2024–2026 market knowledge**, labelled `[ASSUMPTION]`, and must be re-checked against current provider pricing pages before modelling spend. The *structure* of the cost model is sound; plug verified numbers in.

## A. Hosting / server provider matrix

| Provider | Near-RU locations | Indicative price | **Egress cost / TB** | VPN/proxy ToS tolerance | Provisioning API | IPv4 |
|---|---|---|---|---|---|---|
| **Hetzner** | **Finland (Helsinki)**, Germany | cloud from ~€4/mo; dedicated cheap | **~€1/TB overage** after generous included (≈20 TB on cloud) — **cheapest** | **Low tolerance** — acts on abuse complaints, can terminate | Good (hcloud API) | yes (small fee) |
| **OVHcloud** | Germany, France, Poland(?), Finland | VPS from ~€4/mo | Often **unmetered/"unlimited"** (fair-use), low effective $/TB | Moderate; tolerates more than Hetzner | Good | yes |
| **DigitalOcean** | Germany, NL | droplet from $4–6/mo | included 0.5–4 TB, then **~$10/TB** ($0.01/GB) | Moderate; abuse-driven | Excellent | yes |
| **Vultr** | Germany, NL, Sweden, Poland(?) | from $2.50–6/mo | ~$10/TB after included | Moderate | Excellent | yes |
| **Linode/Akamai** | Germany, NL, Sweden | from $5/mo | ~$10/TB after included | Moderate | Excellent | yes |
| **M247** | Many EU edge cities | higher | often large/unmetered | **VPN-friendly** (used by VPN industry) | API available | yes |
| **Leaseweb** | NL, Germany, Finland | mid | large allowances / unmetered options | **VPN-tolerant** | Good | yes |
| **Servers.com** | NL, others | mid | generous | moderate | Good | yes |
| **AWS / GCP / Azure** | Finland(GCP), Germany | high | **~$80–90/TB** — **too expensive for VPN egress** | ToS ok but cost-prohibitive | Excellent | yes |
| **Regional (TR/AM/GE/KZ/RS)** | Turkey, Armenia, Georgia, Kazakhstan, Serbia | varies | varies | varies — vet individually | varies | varies |

**Latency/reliability to Russia (best → good):** Finland ≈ Germany ≈ Netherlands ≈ Poland (lowest latency to European Russia) > Turkey/Serbia > Kazakhstan/Armenia/Georgia (good for southern/eastern users and as diversity). `[ASSUMPTION — geography + standard routing]`

**IP rotation:** assume RKN blocks server IPs continuously; budget for **frequent IP replacement** and keep a provider mix so no single termination kills the fleet. Hetzner's low cost is attractive but its **abuse sensitivity** means pair it with more VPN-tolerant M247/Leaseweb capacity. `[ASSUMPTION]`

**Recommendation:** Start on **Hetzner Finland/Germany + OVH** (cheap bandwidth, low latency) for the bulk, with **M247/Leaseweb** for tolerance/diversity; add **Turkey/Kazakhstan** nodes for routing diversity. Automate provisioning so a blocked node is replaced in minutes.

---

## B. Bandwidth assumptions

- **YouTube data use:** ~0.5 GB/hr (480p), ~1 GB/hr (720p), ~1.5–3 GB/hr (1080p). `[ASSUMPTION — standard figures]`
- **Per-user/month tiers** (only *tunnelled* traffic counts, since selective routing keeps domestic traffic off-VPN — a structural cost advantage):
  - Light **20 GB**, Medium **50 GB**, Heavy **150 GB**, Very heavy **300 GB**.
- **Concurrency:** a modest VPS (e.g. 2–4 vCPU, 1–2 Gbps) comfortably serves a few hundred to ~1,000 light concurrent users; bottleneck is bandwidth/CPU crypto, not RAM. `[ASSUMPTION]`

---

## C. Unit economics model

**Assumptions:** ARPU = **999 ₽ ≈ $11/mo**. Payment+reseller take = **25%** (reseller 15–40% midpoint). Egress priced at two scenarios: **Hetzner-class €1/TB (~$1.1/TB)** and **DO/Vultr-class $10/TB**. Server/overhead ≈ 10% of revenue. Support ≈ 5%. (Plug verified numbers later.)

**Per-user monthly bandwidth cost** (tunnelled GB × $/TB):

| Usage | @ $1.1/TB (Hetzner) | @ $10/TB (DO/Vultr) | @ $85/TB (AWS) |
|---|---|---|---|
| 20 GB | $0.02 | $0.20 | $1.70 |
| 50 GB | $0.06 | $0.50 | $4.25 |
| 150 GB | $0.17 | $1.50 | $12.75 |
| 300 GB | $0.33 | $3.00 | $25.50 |

**Key insight:** on Hetzner/OVH-class bandwidth, **raw egress is nearly negligible** even for heavy users; the dominant costs are **payment/reseller margin (25%)**, **IP-rotation/ops**, and **churn/CAC**. On AWS-class egress, heavy users destroy margin — so **provider choice is the swing variable**.

**Illustrative contribution margin per paying user (Hetzner-class, 50 GB medium):**
- Revenue $11.00 − reseller/payment $2.75 − bandwidth $0.06 − server overhead $1.10 − support $0.55 ≈ **$6.5 gross (~59%)**. `[ASSUMPTION model]`
- Even **heavy 150 GB**: ≈ $11 − $2.75 − $0.17 − $1.10 − $0.55 ≈ **$6.4 (~58%)**.
- On **AWS-class egress at 150 GB**: ≈ $11 − $2.75 − $12.75 − ... = **negative** → never use hyperscaler egress for this.

**Scale scenarios (medium 50 GB, Hetzner-class, 25% take):**

| Paying users | Gross monthly rev | Bandwidth (TB/mo) | Bandwidth $ | Approx. gross profit/mo |
|---|---|---|---|---|
| 1,000 | $11k | 50 TB | ~$55 | ~$6.5k |
| 10,000 | $110k | 500 TB | ~$550 | ~$65k |
| 50,000 | $550k | 2.5 PB | ~$2.75k | ~$325k |
| 100,000 | $1.1M | 5 PB | ~$5.5k | ~$650k |

**Break-even:** with low fixed costs (a handful of VPS + one small team), break-even is plausibly in the **low thousands of paying users**, driven mostly by team + CAC rather than infrastructure. `[ASSUMPTION — depends on headcount/CAC, both UNKNOWN]`

**Sensitivities that actually matter:** (1) reseller margin (15% vs 40% moves gross margin ~15 pts); (2) % heavy/YouTube users × provider egress price; (3) churn (RU blocking events spike both demand *and* churn); (4) IP-rotation/abuse-handling labour. Bandwidth itself is **not** the constraint if you avoid hyperscalers.
