# Russia-Focused Selective VPN — Feasibility Research

Research deliverable evaluating a Russia-focused consumer **selective-routing VPN** app, with **payment & distribution feasibility treated as the gating priority** (ahead of infrastructure buildout), per the research handoff.

## Start here
➡️ **[`russia-vpn-research/00-EXECUTIVE-SUMMARY.md`](russia-vpn-research/00-EXECUTIVE-SUMMARY.md)** — go/no-go, best+backup payment option, headline recommendations, risk list.

## Contents
| File | Topic |
|---|---|
| [00-EXECUTIVE-SUMMARY](russia-vpn-research/00-EXECUTIVE-SUMMARY.md) | Executive summary, go/no-go, recommendations table |
| [01-payment-feasibility](russia-vpn-research/01-payment-feasibility.md) | **Gating analysis** — options A–F, provider matrix, recommended + backup flow |
| [02-distribution-android-ios](russia-vpn-research/02-distribution-android-ios.md) | Google Play / RuStore / APK and Apple App Store removal risk |
| [03-selective-routing-and-protocols](russia-vpn-research/03-selective-routing-and-protocols.md) | Per-app routing feasibility + protocol comparison + initial whitelist |
| [04-competitor-matrix-and-pricing](russia-vpn-research/04-competitor-matrix-and-pricing.md) | Competitor table + pricing recommendation |
| [05-infrastructure-and-unit-economics](russia-vpn-research/05-infrastructure-and-unit-economics.md) | Hosting matrix + cost model (1k/10k/50k/100k users) |
| [06-legal-and-compliance](russia-vpn-research/06-legal-and-compliance.md) | Russian VPN law, OFAC/EU sanctions, jurisdiction, logging |
| [08-mvp-architecture-and-payment-flow](russia-vpn-research/08-mvp-architecture-and-payment-flow.md) | Recommended MVP product + backend + activation flow |
| [09-open-questions-and-next-actions](russia-vpn-research/09-open-questions-and-next-actions.md) | Must-verify list, risks, go/no-go conditions, next actions |

## How to read the confidence labels
- `[CONFIRMED]` — sourced (2024–2026), citation inline.
- `[ASSUMPTION]` — reasonable inference, not directly sourced.
- `[UNKNOWN]` — needs live legal/payment-provider confirmation.

> **Method note.** Live web verification was cut short by a platform rate limit and then a hard search-session cap. Core payment/distribution/blocking facts and three subagent deep-dives (Windscribe; OFAC/EU sanctions + payment rails; UAE jurisdiction) are reflected; remaining gaps are explicitly labelled and listed in file `09`. Re-run the throttled angles after the cap resets to firm up the competitor pricing matrix, live hosting egress prices, and Russian-statute detail.

## Bottom line
**Conditional GO.** The product is technically feasible and demand is high. The single gating dependency is a **reseller/voucher → activation-code** payment partner that collects rubles in Russia (SBP/cards) and settles to a non-Russian entity — the model Windscribe already uses via "VPNPay." Secure that + counsel sign-off, then ship an **Android-first** MVP on obfuscated WireGuard with per-app selective routing.
