# 04 — Competitor Matrix & Pricing

> **Confidence caveat.** Only the **Windscribe** row was fully verified by a completed subagent deep-dive (sources inline below). The other rows mix confirmed market facts (Apple/Google removal behaviour, general payment closure to RU) with domain knowledge and should be **re-verified for current 2026 pricing/availability** before use — live re-verification was cut off by the search session cap. Items not freshly sourced are marked `[ASSUMPTION]`.

## A. Competitor matrix

| Product | Works in RU 2025–26 | Android / iOS | In Play / App Store (incl. RU) | How a Russian pays | RU cards? | Reseller / code? | Split tunnel | Price /mo | Price /yr | Devices |
|---|---|---|---|---|---|---|---|---|---|---|
| **Windscribe** ✅verified | Yes, with "Circumvent Censorship" (AmneziaWG) mode; ~90% default-traffic drop in 2025 blocks | Both (dedicated RU/Iran apps late-2025) | Play: present (Google resisted removals); RU App Store: unclear | **Reseller VPNPay** (SBP/RU card → voucher code); BTC | No (direct) / Yes (via VPNPay) | **Yes (VPNPay vouchers)** | Yes (Win/mac/Android) | ~$9 | ~$69 (~$5.75/mo) | **Unlimited** |
| **AdGuard VPN** | Generally works `[ASSUMPTION]` | Both | Play yes; RU App Store uncertain | foreign card / site | mostly no `[ASSUMPTION]` | `[UNKNOWN]` | Yes (app exclusions) | ~$11–13 (brief's benchmark) | ~$4–6/mo equiv `[per brief]` | ~10 `[ASSUMPTION]` |
| **Proton VPN** | Works; free tier popular; anti-censorship (Stealth) | Both | Pulled from **RU App Store** (Apple) `[ASSUMPTION/likely]`; Play yes | foreign card / PayPal / **crypto**; free tier | no | no `[ASSUMPTION]` | partial | ~$10 | ~$5/mo | up to 10 |
| **Mullvad** | Works but flat-rate, privacy-first; less RU-tuned | Both | Play yes; App Store yes (global) | **flat €5/mo**, foreign card/cash/crypto; **no RU rails** | no | voucher codes (its own) | limited | €5 | €5/mo (no discount) | 5 |
| **Amnezia VPN** | **Yes — self-host model**, OSS; built for RU censorship | Both + desktop | Play yes; App Store varies | **free (self-hosted)**; you rent your own VPS | n/a (you pay host) | n/a | n/a (own server) | free (host cost) | free | self |
| **Outline (Jigsaw)** | Shadowsocks; partial, degrading | Both + desktop | yes | free client; you run server | n/a | access keys | n/a | free | free | self |
| **HideMy.name** | RU-facing service | Both | APK/site | **RU cards / SBP likely** `[ASSUMPTION]` | likely yes | likely codes | `[UNKNOWN]` | RU-priced `[UNKNOWN]` | `[UNKNOWN]` | `[UNKNOWN]` |
| **Planet VPN (Free VPN Planet)** | RU-popular, free tier | Both | yes | freemium; foreign card for paid | `[UNKNOWN]` | `[UNKNOWN]` | `[UNKNOWN]` | ~$3–10 `[ASSUMPTION]` | `[UNKNOWN]` | `[UNKNOWN]` |
| **NordVPN** | Works w/ obfuscated servers; pulled RU servers 2019 | Both | Play yes; RU App Store removals likely `[ASSUMPTION]` | foreign card / crypto; **no RU rails** | no | retail keys (Amazon etc.) | Yes (Android) | ~$12 | ~$4–5/mo | 10 |
| **Surfshark** | Works w/ obfuscation | Both | Play yes; RU App Store uncertain | foreign card / crypto | no | retail keys | Yes (Bypasser) | ~$13 | ~$3–4/mo | unlimited |
| **ExpressVPN** | Works w/ obfuscation; premium | Both | Play yes; RU App Store uncertain | foreign card / **BTC** | no | retail keys | Yes | ~$13 | ~$7/mo | 8 |
| **Telegram-bot VPN sellers** | Yes — dominant grey channel | config/app | n/a (bot) | **SBP, RU cards, wallets via RU PSP** | **yes** | **yes (codes/configs)** | depends on client | ~100–300 ₽/mo `[ASSUMPTION]` | varies | varies |

**Strategic reads:**
1. **Payment is the moat, not the tech.** Every Western incumbent fails the same way: they cannot take ordinary Russian payments, so Russians either use **foreign cards, crypto, or resellers**. Windscribe's explicit **VPNPay reseller** is the template to beat. `[CONFIRMED]`
2. **Reliability is the second axis.** Default protocols are being blocked; the winners ship obfuscation (AmneziaWG/Reality/Stealth) and keep updating. `[CONFIRMED]`
3. **Selective routing is under-served as a headline feature** — most offer split tunnel as a buried setting, not as the core "doesn't break your banking app" promise. That's your positioning.

Verified Windscribe sources: windscribe.com/blog/buy-windscribe-in-russia; capterra.com/p/167609/Windscribe/pricing; windscribe.com/features/split-tunneling; techradar VPN-blocks/Russia coverage 2025–26.

---

## B. Pricing recommendation

**Willingness-to-pay context** `[ASSUMPTION — pricing benchmarks per brief + competitor list; the dedicated WTP subagent was rate-limited]`: AdGuard-class ≈ $10–13/mo, $4–6/mo annual; Windscribe ~$9/mo, ~$69/yr; mass-market global VPNs ~$3–5/mo on annual promos. Russian users paying via reseller already accept a markup for "it just works."

### Three plan structures

| Plan | Price | Equivalent | Devices | Notes |
|---|---|---|---|---|
| **Monthly** | **899–999 ₽/mo** (~$10–11) | — | 5 | Anchor; matches AdGuard/Windscribe tier |
| **Annual** | **4,490–5,990 ₽/yr** (~$50–67) | ~₽375–500/mo | 5 | Best value; improves cash-up-front & churn |
| **Family / multi-device** | **1,499–1,999 ₽/mo** | — | 10 | Per the brief's family hypothesis |

**Add-ons / mechanics:**
- **Trial:** 3 days full, or a limited-GB free tier (e.g. 5–10 GB/mo) — Windscribe's 10 GB free is the reference. Free tier doubles as a top-of-funnel and an "emergency" mode.
- **Prepaid codes** in 1/3/12-month SKUs for the reseller channel (Option F).
- Avoid a hard **bandwidth cap** on paid (Windscribe users complain about an undisclosed soft cap) — a cap reduces perceived value; instead use fair-use throttling on abuse. `[CONFIRMED complaint pattern]`
- **Selective "doesn't break local apps" mode** is the premium justification vs cheaper global VPNs — lead marketing with it.

**Verdict:** 999 ₽/mo is acceptable and on-market; annual at ~5,000 ₽ is attractive; a family plan is worth A/B testing. Price in **RUB** for resellers and **USD** for the foreign-card channel.
