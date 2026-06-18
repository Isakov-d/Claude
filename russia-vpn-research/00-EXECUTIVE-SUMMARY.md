# Russia-Focused Selective VPN — Feasibility Research Report

**Prepared:** 2026-06-15 · **Scope:** Payment & distribution feasibility (gating), product/technical feasibility, competitors, infrastructure, unit economics, legal/compliance.
**Confidence convention used throughout:** `[CONFIRMED]` (sourced, 2024–2026) · `[ASSUMPTION]` (reasonable inference, not directly sourced) · `[UNKNOWN]` (needs live legal/provider confirmation).

> **Research-integrity note.** This report was assembled under a degraded environment: a platform-wide rate limit and then a hard web-search session cap (resets 00:30 UTC) cut live verification short. Three subagent deep-dives completed cleanly (Windscribe competitor profile; a detailed OFAC/EU sanctions + payment-rails memo; a UAE-jurisdiction memo) and are reflected here. Several other angles (full competitor matrix, hosting price tables, Russian VPN-law specifics) rest more on a mix of confirmed search hits plus domain knowledge and are labelled accordingly. **Do not treat `[ASSUMPTION]`/`[UNKNOWN]` items as decision-grade until verified.** A short list of must-verify items is in `09-open-questions-and-next-actions.md`.

---

## 1. Executive summary

A Russia-focused selective-routing VPN is **technically and commercially feasible**, and demand is unusually strong right now: as of 2026 Russia has escalated from throttling to outright blocking of YouTube, and Telegram/WhatsApp have been blocked in waves, with Telegram's CEO publicly urging Russians to "stock up" on VPNs `[CONFIRMED]`. Roskomnadzor (RKN) had blocked **469 VPN services by February 2026** `[CONFIRMED]`, so the market rewards apps that *keep working* through obfuscation and graceful failover — exactly the product thesis here.

**The single hardest problem is the one you correctly prioritised: getting paid.** The clean, sanctions-safe channels (Stripe, PayPal, Paddle/FastSpring merchant-of-record, direct Russian-card acquiring settling abroad) are all **closed to Russia** `[CONFIRMED]`. Russian-issued Visa/Mastercard work only inside Russia; Mir is sanctioned (NSPK designated Feb 2024) and its foreign acceptance has collapsed `[CONFIRMED]`. The only payment architecture that simultaneously (a) lets ordinary Russians pay with the methods they actually have (SBP, Russian cards, SberPay) and (b) lets a non-Russian company receive money abroad is the **reseller / activation-code (voucher) model** — which is precisely what Windscribe does today via its authorised reseller "VPNPay," and what the entire Telegram-bot VPN economy runs on `[CONFIRMED]`. This also happens to be the cleanest fit for App Store / Play policy, because the app only ever *redeems a code* and never processes a payment.

**Go / no-go: conditional GO**, gated on one diligence item — securing or building a reseller/settlement partner that can collect RUB locally and remit to your foreign entity under a wholesale-code contract. If that partner exists, the rest (Android-first selective VPN on obfuscated WireGuard, Hetzner/OVH-class hosting near Russia, ~999 ₽/mo pricing) is well-trodden and the unit economics are healthy. If it does not, the business is limited to the smaller "Russians with foreign cards" segment, which is fine for an MVP paid-validation but not for scale.

---

## 2. Headline recommendations

| Decision | Recommendation | Confidence |
|---|---|---|
| **Best payment flow** | **Reseller/voucher → activation code**, decoupled from the app. User pays a reseller in RUB (SBP/card); reseller issues a code; your backend activates the license; reseller settles to your foreign entity under a wholesale contract. | High |
| **Backup payment flow** | **Foreign-card direct checkout** (Stripe/Paddle) for the subset of Russians holding non-Russian (KZ/AM/GE/AE/EU) cards + diaspora. Legal and simple; smaller TAM. | High |
| **Best Android path** | **Free app on Google Play** (Google has largely resisted RKN removal demands) **+ website/Telegram APK as the resilient fallback**, both using external code activation (Play Billing is unusable in Russia anyway). | High |
| **iOS** | **Phase 2, higher risk.** Apple complies aggressively with RKN (≈60–100 VPNs pulled from the Russian App Store 2024–25). Ship free + code-activation, expect Russian-storefront removal, lean on non-RU Apple IDs / TestFlight early. | Medium |
| **Protocol/transport** | **WireGuard core + obfuscation (AmneziaWG / VLESS+Reality)** with automatic failover. Plain WG/OpenVPN are increasingly DPI-blocked. | Medium |
| **Selective routing** | **Android per-app split tunnel = feasible for MVP** (native `VpnService` allow/deny lists). **iOS true per-app routing is NOT available to consumer apps** (MDM-only); use include/exclude routes + on-demand rules instead. | High |
| **Hosting** | **Hetzner (Finland/Germany) + OVH** for cheap bandwidth and low latency to Russia; **M247/Leaseweb** where VPN tolerance matters; budget for frequent IP rotation. | Medium |
| **Company jurisdiction** | **Not the UAE** (restricts VPNs, Russia-linked banking de-risking). Favour an EU (Estonia/NL) or privacy-brand (CH/Panama/BVI) entity; keep the reseller/RUB-collection layer separate. | Medium |
| **Pricing** | Monthly ≈ **899–999 ₽**, annual ≈ **4,490–5,990 ₽** (~₽375–500/mo equiv.), 5 devices; 3-day or limited-GB trial. Matches AdGuard/Windscribe-class willingness-to-pay. | Medium |

---

## 3. Report index

1. `00-EXECUTIVE-SUMMARY.md` — this file
2. `01-payment-feasibility.md` — **the gating analysis**: options A–F, provider matrix, recommended + backup flow
3. `02-distribution-android-ios.md` — Google Play / RuStore / APK and Apple App Store risk
4. `03-selective-routing-and-protocols.md` — per-app routing feasibility + protocol comparison + initial whitelist
5. `04-competitor-matrix-and-pricing.md` — competitor table + pricing recommendation
6. `05-infrastructure-and-unit-economics.md` — hosting matrix + cost model (1k/10k/50k/100k users)
7. `06-legal-and-compliance.md` — Russian VPN law, OFAC/EU sanctions, jurisdiction, logging policy
8. `08-mvp-architecture-and-payment-flow.md` — recommended MVP product + backend + activation flow
9. `09-open-questions-and-next-actions.md` — must-verify list, risks, go/no-go conditions

---

## 4. Top risks (one-line each)

- **Settlement-out-of-Russia is the make-or-break.** Collecting RUB almost always touches a Russian-licensed PSP (YooKassa/CloudPayments) that settles to a Russian bank; moving that money to your foreign entity is the genuinely hard, compliance-heavy step. The reseller model externalises it — but you must vet the partner. `[CONFIRMED problem / partner = UNKNOWN]`
- **Platform removal & blocking churn.** Apple removes VPNs from the RU store; RKN blocks server IPs continuously → ongoing IP-rotation + obfuscation-maintenance cost. `[CONFIRMED]`
- **Sanctions exposure if you touch US/EU rails.** OFAC General License 25G (Oct 2024) authorises internet-communications services to Russia and is your friend, but "VPN" isn't named explicitly — get a counsel sign-off. `[CONFIRMED GL exists / VPN-naming UNKNOWN]`
- **Russian advertising/promotion ban** on circumvention tools (2024) constrains in-Russia marketing. `[CONFIRMED in outline / exact statute UNKNOWN]`
