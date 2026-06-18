# 08 — Recommended MVP Architecture & Payment Flow

## A. MVP product (Android-first)
- **One-tap connect** with three modes:
  - **Smart (recommended)** — tunnels a curated, remotely-updatable list of blocked services (YouTube, Telegram, WhatsApp, Meta, Discord, X, Spotify, Netflix); leaves Russian banking/gov/maps/marketplaces direct.
  - **All traffic** — full tunnel.
  - **Selected apps/websites only** — user-chosen per-app allowlist (Android `VpnService`).
- **Auto best-server selection** with protocol/server failover; clear "reconnecting/switching" states.
- **Subscription status + remaining validity**; **enter access code / login / activate**.
- **Russian UI** (English optional). Minimal jargon. **No in-app crypto, no Play Billing, no Apple IAP dependency.**

## B. Backend components
- **Account service** (anonymous account or login).
- **License / activation-code service** — generate, redeem (single-use, bind-on-first-use), expire, revoke; the integration point for *all* payment channels.
- **Payment/reseller integration layer** — wholesale code issuance + reconciliation per reseller; foreign-card web checkout (Stripe/Paddle) writes to the same license service; Telegram-bot channel writes here too.
- **VPN credential provisioning** — issues per-user WG/AmneziaWG/VLESS configs on activation; revokes on expiry.
- **Server registry + health monitoring** — live status, load, block-detection; **auto-disable + auto-replace** blocked/overloaded nodes; push updated endpoints to clients out-of-band.
- **Bandwidth accounting** (fair-use), **device/session limits**, **admin dashboard**, **support tools**, **abuse/fraud controls** (SDN/region screening, code-fraud detection).

## C. Payment-activation flow (decoupled — the core design principle)
```
1. Install app → 2. Anonymous account / login → 3. Trial granted (3-day or limited-GB)
4. Buy via approved channel:
     • Reseller / Telegram bot  → pays RUB (SBP/card) → gets CODE      ← primary
     • Foreign-card web checkout (Stripe/Paddle) → license direct      ← backup
     • Prepaid gift code (1/3/12-mo)                                   ← retail
5. Enter code (or auto-link if web purchase) → 6. Backend validates →
7. Subscription activates → 8. App provisions VPN credentials → 9. Connect
```
**Why decoupled:** the VPN client only ever asks "is there a valid license?" Any channel activates the same license, so you can add/swap payment partners without touching the app or risking app-store rules (the app never shows a price or a buy button).

## D. Phasing
- **Phase 0 (validation):** Android APK + Google Play free app; foreign-card checkout **and** one reseller/Telegram-bot partner live; WireGuard + AmneziaWG; Smart + per-app modes; 3–5 server nodes (Hetzner FI/DE + OVH).
- **Phase 1:** scale resellers, add VLESS+Reality, server auto-rotation, family plan, more locations (NL/TR/KZ).
- **Phase 2:** iOS (free + code activation; expect RU-store removal; TestFlight first), desktop split tunnelling.

## E. What must be true for this to ship
1. A vetted **reseller/settlement partner** (the gating dependency — see `01` and `09`).
2. Counsel sign-off on **GL 25G framing + reseller structure** and the **code-redeem-only** app posture.
3. A maintained **obfuscation + IP-rotation** capability (ongoing ops, not a one-off).
