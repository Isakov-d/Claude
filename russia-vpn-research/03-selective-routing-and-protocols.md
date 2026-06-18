# 03 — Selective Routing & Protocols

## A. Selective / per-app routing feasibility

### Android — ✅ feasible for MVP
- Android's `VpnService` natively supports **per-app split tunnelling** via `addAllowedApplication()` (allowlist: only these apps go through the tunnel) and `addDisallowedApplication()` (denylist: these bypass it). This is exactly the "route YouTube/Telegram/Meta through VPN, leave banking/gov/maps direct" behaviour. `[CONFIRMED — standard Android API; corroborated by Windscribe shipping per-app split tunnel on Android]`
- **Two modes** map directly to the product spec: *Inclusive* (only selected apps tunnelled = "Selected apps only") and *Exclusive* (selected apps bypass = everything-else-tunnelled). Windscribe ships exactly this. `[CONFIRMED]`
- **Domain-/service-based routing** (e.g. "all YouTube domains") is harder than app-based: you either resolve target domains to IP ranges and route by IP, or run an in-tunnel DNS/SNI sniffer to classify flows. Workable but more engineering; QUIC/UDP and CDN IP sharing complicate it. **For MVP, do per-app first; add domain rules later.** `[ASSUMPTION — well-known limitation]`
- "**Smart mode**" = a curated default allowlist of known-blocked apps/services shipped as a remotely-updatable ruleset.

### iOS — ⚠️ constrained
- **True per-app VPN routing is NOT available to consumer apps** on iOS. Per-app VPN is an **MDM/managed-device** capability only. A normal App Store app using a **Packet Tunnel Provider (NetworkExtension)** controls the whole device tunnel and can include/exclude **IP routes** and use **on-demand connection rules** (by domain/SSID), but cannot bind the tunnel to specific third-party apps. `[CONFIRMED — long-standing iOS limitation; corroborated by competitors not offering iOS split tunnel]`
- **Practical iOS behaviour:** ship "All traffic" + "Smart (exclude a maintained list of Russian/banking/gov IP ranges via excludeLocalNetworks + exclude-routes)". You approximate selective routing by **excluding** domestic destinations rather than **including** specific apps.
- Net: **selective-by-app is an Android-led differentiator**; iOS gets a coarser "smart exclude" version.

### Desktop (later)
- **Windows/macOS:** split tunnelling is mature — WireGuard `AllowedIPs`, app-based rules (Windscribe does both app and IP/hostname on Windows). Not an MVP dependency. `[CONFIRMED]`

---

## B. Protocols / transports

### What's happening in Russia (2024–2026)
- RKN/TSPU DPI has escalated from throttling to **blocking**; **469 VPN services blocked by Feb 2026** `[CONFIRMED]`. **Plain WireGuard and OpenVPN are increasingly detected/blocked**; success now depends on **obfuscation**. `[CONFIRMED direction — Windscribe reports ~90% RU traffic drop on default protocols, recovered via its censorship mode]`
- Windscribe's working Russia mode is built on **AmneziaWG** (obfuscated WireGuard). `[CONFIRMED]`

### Comparison

| Transport | Works in RU now | Obfuscated | Mobile SDK | Per-app routing | App-store risk | Ops/rotation |
|---|---|---|---|---|---|---|
| **WireGuard (plain)** | degrading/blocked | no | excellent (wireguard-go, kernel) | via VpnService | low | easy, cheap |
| **AmneziaWG** (obf. WG) | **yes** | yes | good (Amnezia is OSS) | via VpnService | low | easy; tune params |
| **VLESS + XTLS-Reality** | **yes (strong)** | yes (mimics TLS) | via Xray/sing-box libs | via VpnService | low (looks like HTTPS) | moderate; cert/SNI mgmt |
| **Shadowsocks / Outline** | partial/degrading | light | good (Outline SDK) | via VpnService | low | easy, but more detectable now |
| **OpenVPN** | mostly blocked | no (unless +obfs) | mature | via VpnService | low | heavy |
| **Cloak / obfs4 (pluggable)** | helps as wrapper | yes | libs exist | wrapper | low | extra layer to maintain |

### Recommendation
- **Core = WireGuard** for performance/battery + **obfuscated transport = AmneziaWG and/or VLESS+Reality** for censorship resistance, with **automatic protocol/server failover** ("connect to best working server"). `[ASSUMPTION grounded in confirmed competitor behaviour]`
- Keep transports **modular and server-side-rotatable**; ship rule/endpoint updates out-of-band so a blocked config self-heals without an app update.
- *(Per the brief, this stays at architecture level — no operational evasion detail.)*

### Initial whitelist (Smart mode default)
YouTube, Telegram, WhatsApp, Instagram/Facebook/Meta, Discord, X/Twitter, Spotify, Netflix, plus an updatable list. **Excluded (stay direct):** Russian banks, Gosuslugi/gov portals, Yandex Maps/2GIS, delivery & marketplace apps (Wildberries/Ozon), domestic streaming. Ship as a **remotely-updatable ruleset** so you can react to new blocks without an app release. `[ASSUMPTION — matches product spec]`

### Graceful failure
On route/server failure: auto-retry next protocol → next server → surface a clear "reconnecting / switching server" state, never a silent dead tunnel; keep domestic traffic flowing (fail-open for excluded destinations, fail-closed only for tunnelled ones if the user opts into a kill-switch).
