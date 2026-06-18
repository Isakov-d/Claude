# 02 — Distribution: Android & iOS

## A. Android (MVP-first)

### Confirmed landscape
- **Google Play is still reachable by users in Russia**, and Google has **largely resisted** RKN removal demands: Russia issued **212 VPN-removal orders against the Play Store in 2025**, but only **~6 VPNs were actually pulled** from the Russian Play Store. `[CONFIRMED — techradar]`
- **Google Play Billing is unusable for Russian users** (Google disabled paid transactions in Russia in 2022). So you **cannot** rely on Play Billing regardless — an **external activation/login flow is necessary anyway**, and a *free* app with external code activation is the normal pattern. `[CONFIRMED billing-disabled / ASSUMPTION on policy fit — verify]`
- **Developer payouts** must go to a non-Russian bank account / non-RU developer entity (Russian payout is restricted). Incorporate the publisher outside Russia. `[ASSUMPTION — verify with your entity]`
- **Direct APK** distribution works but adds friction: Play Protect warnings, Android 13+ restricted-settings prompts for sideloaded apps requesting sensitive permissions, and a manual "allow unknown sources" step. Conversion drops, but the audience (censorship-circumvention seekers) is unusually willing. `[ASSUMPTION]`
- **Alternative stores:** **RuStore** (operated by VK, state-affiliated; now mandated for preinstall on devices sold in Russia) is large but an **unlikely/hostile home for a circumvention VPN** — do not depend on it. Huawei AppGallery is a minor supplement. `[ASSUMPTION — RuStore VPN policy = UNKNOWN, but state affiliation makes approval improbable]`
- **VPNService API:** Google Play requires a `VpnService` use declaration; VPN apps are permitted if they meet policy (no data exfiltration, clear disclosure). `[ASSUMPTION — standard policy; confirm current text]`

### Recommended Android launch path (ranked)
1. **Google Play, free app, external code/login activation** — widest reach while it lasts; no Play Billing dependency.
2. **Website APK + Telegram-channel APK** — the resilient fallback; assume Play removal is possible and keep this primary distribution warm from day one.
3. **Auto-update outside Play** for the APK build (in-app updater) so blocked/removed users still get new obfuscation.
4. RuStore/AppGallery only opportunistically.

**Verdict:** Android-first is correct. Per-app selective routing is feasible (see `03`), Play tolerates VPNs better than Apple, and the APK fallback de-risks removal.

---

## B. iOS (Phase 2, higher risk)

### Confirmed landscape
- **Apple complies aggressively with RKN.** Apple removed **~60 VPN apps in 2024** and roughly **~100 are now unavailable** on the **Russian** App Store. `[CONFIRMED — techradar]`
- **Apple IAP is unusable for Russian users** anyway (Russian cards don't work; Apple-Account top-up via phone billing was **blocked in April 2026**). So, as on Android, you must rely on **external code/login activation**. `[CONFIRMED]`
- A **free app activated by login/redeem-code** is technically allowed; App Store rule **3.1.1** requires IAP for in-app digital purchases, but an app that merely *unlocks* an account purchased elsewhere (no in-app buy button/link) is the standard workaround used by services. The 2025 US anti-steering injunction loosened external-link rules, but **don't rely on linking out from the RU app** — keep purchase entirely off-app. `[ASSUMPTION — confirm with counsel/App Review]`
- **NetworkExtension / Personal VPN entitlement** is required and granted to legitimate developers; approval is routine for real VPNs but review scrutiny is higher than Android. `[ASSUMPTION]`
- **TestFlight** is viable for early validation (up to 10k external testers) and sidesteps public-store listing initially. **Enterprise distribution** for a consumer audience is against Apple rules and not viable. EU alternative marketplaces don't help Russia. `[ASSUMPTION]`

### iOS recommendation
- **Defer iOS until after Android validation.** Ship it as: free app + code/login activation; expect **Russian-storefront removal** and plan around it (users install via a **non-Russian Apple ID**, a common, user-side practice). Use **TestFlight** for the earliest paying cohort.
- Treat iOS as important for credibility/coverage but **never the first dependency**. `[ASSUMPTION — matches the brief's hypothesis]`

---

## C. Cross-platform principle
Keep **all** purchase off-device (web/bot/reseller). Both stores then see only a free app that "activates a subscription you already own" — the lowest-friction compliance posture on both platforms, and it makes the APK/TestFlight fallbacks drop-in equivalents.
