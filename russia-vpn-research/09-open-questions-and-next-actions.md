# 09 — Open Questions, Risks & Next Actions

## A. Must-verify before committing capital (ranked)

| # | Question | Why it gates the decision | Status |
|---|---|---|---|
| 1 | **Is there a reseller/partner that will collect RUB in Russia and settle to your foreign entity** under a wholesale-code contract (identity, margin, settlement mechanism, KYB)? | The entire payment thesis (and the go/no-go) rests on this. Without it you're limited to foreign-card buyers. | `[UNKNOWN]` |
| 2 | Counsel confirmation that the product fits **OFAC GL 25G**, and that the **reseller/settlement structure** doesn't trip EU 20th-package "payment-agent" rules. | Determines whether the structure is lawful as designed. | `[UNKNOWN]` |
| 3 | Will any **CIS PSP/acquirer (AM/KZ/GE/KG)** board a non-resident digital-services merchant reaching Russian buyers? | A direct CIS rail would reduce reseller dependence. Reportedly hard post-Mir-sanctions. | `[UNKNOWN]` |
| 4 | Each candidate **PSP's ToS on VPN** merchant category. | VPN is often a restricted category. | `[UNKNOWN]` |
| 5 | Apple/Google confirmation (or precedent) that a **code-redeem-only free app** passes review. | Distribution depends on it. | `[ASSUMPTION — strong precedent, confirm]` |
| 6 | **Share of target users holding a usable foreign card** (sizes the backup channel & MVP TAM). | Determines viability of foreign-card-only MVP. | `[UNKNOWN]` |
| 7 | Current **Russian statute detail**: end-user VPN-use penalties, the 2024 advertising ban's exact scope, 2025–26 amendments. | Sets marketing constraints and team-location rules. | `[ASSUMPTION — confirm with RU counsel]` |
| 8 | Live **hosting egress prices** + each provider's **current VPN-abuse stance**. | Swing variable in unit economics. | `[ASSUMPTION — re-price]` |
| 9 | Up-to-date **competitor pricing/availability** (only Windscribe verified here). | Pricing calibration. | `[ASSUMPTION — re-verify]` |
| 10 | Whether **Lemon Squeezy / other MoRs** accept any Russian-linked flows. | Minor; foreign-card alternative. | `[UNKNOWN]` |

## B. Confirmed vs assumed vs unknown — quick map
- **CONFIRMED:** RU-issued Visa/MC domestic-only; Mir sanctioned & internationally collapsed; Stripe/PayPal/Paddle closed to RU; Apr-2026 Apple-billing block; Google resisted Play removals (~6 pulled of 212 demanded); Apple pulled ~60–100 VPNs from RU App Store; 469 VPNs blocked by Feb 2026; YouTube/Telegram/WhatsApp blocked; Windscribe uses VPNPay reseller + AmneziaWG; OFAC GL 25G exists; embargoed-region list; Android `VpnService` per-app routing; iOS per-app VPN is MDM-only.
- **ASSUMPTION:** reseller margins 15–40%; hosting prices; non-Windscribe competitor pricing; unit-economics figures; RU statute mechanics; jurisdiction structuring.
- **UNKNOWN (needs live confirmation):** the specific reseller/settlement partner; CIS acquirer onboarding; per-PSP VPN ToS; exact app-review outcome; foreign-card user share; exact 2026 EU 21st-package scope; GL 25G→VPN counsel mapping.

## C. Top risks
1. **Settlement-out-of-Russia partner doesn't materialise / isn't clean** → business shrinks to foreign-card niche. *(Mitigate: line up 2–3 reseller partners early; KYB them.)*
2. **Platform removal + continuous IP blocking** → ongoing ops cost. *(Mitigate: APK/TestFlight fallback, multi-provider fleet, auto-rotation, obfuscation maintenance.)*
3. **Sanctions misstep via US/EU rails or a non-compliant payment agent.** *(Mitigate: counsel sign-off, minimise US nexus, SDN/region screening, separate reseller layer.)*
4. **In-Russia footprint creates personal/legal exposure.** *(Mitigate: no staff/servers/marketing entity in Russia.)*
5. **Demand is event-driven** (spikes on blocks, churns after) → volatile retention. *(Mitigate: annual plans, prepaid codes, free-tier funnel.)*

## D. Go / no-go
**Conditional GO.** Proceed to a **2–4 week diligence sprint** on items #1–#5 above. If a clean reseller/settlement partner + counsel sign-off land, green-light the Android MVP (foreign-card + reseller/bot in parallel). If not, **either** run a smaller foreign-card-only MVP to validate product/pricing **or** hold.

## E. Recommended next actions (sequenced)
1. **Payment diligence sprint** — source & KYB 2–3 reseller/settlement partners; get one to commit to wholesale codes + foreign settlement. *(gating)*
2. **Legal sprint** — sanctions counsel on GL 25G mapping, reseller/payment-agent structure, and jurisdiction (EU vs CH/Panama/BVI; reseller layer in CIS).
3. **Foreign-card backup live** — stand up Stripe/Paddle checkout for the diaspora/foreign-card segment to start paid validation immediately (low dependency).
4. **Tech spike** — Android `VpnService` per-app + AmneziaWG, 3–5 nodes (Hetzner FI/DE + OVH), license/activation-code service.
5. **Re-run the throttled research** post-reset to firm up: full competitor pricing matrix, live hosting egress prices, RU statute detail, CIS-acquirer onboarding.
