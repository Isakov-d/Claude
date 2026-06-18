# 06 — Legal & Compliance

> Two subagent memos fed this file: a detailed **OFAC/EU sanctions + payment-rails** memo and a **UAE jurisdiction** memo (both sourced inline). Russian-domestic-law specifics mix confirmed search hits with domain knowledge; treat statute-level detail as `[ASSUMPTION]` pending counsel.

## A. Russian law (operating a Russia-facing VPN)

- **Using a VPN is not, in itself, criminalised for end-users** as of 2024–2026; the regime targets *providers* and *promotion*. `[ASSUMPTION — widely reported; confirm current Criminal/Administrative Code text]`
- **2017 "VPN law"** (amendments to the Information Law) requires VPN/anonymiser services to block access to the RKN registry of banned sites, on pain of being blocked themselves. Non-complying services get blocked — **469 VPN services blocked by Feb 2026**. `[CONFIRMED blocking count; ASSUMPTION on statute mechanics]`
- **March 2024:** Russia **banned advertising/promotion of VPNs and circumvention methods**. This constrains in-Russia marketing (ASO, influencer, paid) — lean on word-of-mouth, Telegram channels operated outside Russia, and reseller distribution. `[CONFIRMED in outline; exact regulation = UNKNOWN]`
- **2024–2026 escalation:** discussion/introduction of fines for *searching* "extremist" content and for some VPN-related activity; YouTube blocked, Telegram/WhatsApp blocked in waves. The trajectory is tightening. `[CONFIRMED direction; specific fine statutes = UNKNOWN]`
- **Exposure of a company *outside* Russia:** RKN can block your IPs/domains and pressure app stores, but has limited direct enforcement reach over a foreign entity. **Real exposure lands on anything/anyone inside Russia** — local staff, local marketing, local payment collectors, local servers. **Keep no operational footprint or personnel in Russia.** `[ASSUMPTION]`

## B. Western sanctions (your real compliance regime)

From the sanctions subagent (sources inline there):
- **You are bound by the regime where you incorporate/bank/operate.** A non-US/EU/UK entity is **not automatically** a US/EU person — but you **pull yourself into OFAC jurisdiction** the moment you use **USD clearing, US payment rails (Stripe/PayPal/US acquirer), or US infrastructure** (US nexus). `[CONFIRMED]`
- **OFAC General License 25G (30 Oct 2024)** authorises transactions ordinarily incident to **telecommunications and internet-based communications** with Russia (messaging, web browsing, web hosting, domain registration, **user-authentication services**, etc.). This is the **strongest positive footing** for an internet-access product — but **"VPN" is not named explicitly**; get counsel to map your product onto GL 25G. `[CONFIRMED GL / VPN-naming UNKNOWN]`
- **Screen** customers and resellers against **OFAC SDN + EU/UK lists and the 50% rule**. Ordinary Russian residence is **not** a designation. `[CONFIRMED]`
- **Geo-block comprehensively embargoed regions:** **Crimea, Donetsk (DNR), Luhansk (LNR), Kherson, Zaporizhzhia** (E.O. 13685 / 14065). Block by IP-geolocation + billing postal code; OFAC permits reasonable reliance on maps/postal codes. `[CONFIRMED]`
- **Payment rails reality:** Stripe/PayPal/Russian-bank cards/Mir are closed or impractical/risky; the clean direct channel is **foreign-issued cards held by Russians**. **Crypto is the hottest enforcement zone** (Garantex dismantled Mar 2025; Grinex/Exved/A7A5 sanctioned Aug 2025; Tether freezes flagged USDT) and is rightly **excluded as primary**. `[CONFIRMED]`
- **EU is tightening fastest:** 14th package (Jun 2024) SPFS ban; **20th package (~Apr 2026)** bans Russia's crypto providers, digital ruble, RUBx, and **"payment agents"** (non-financial intermediaries moving cross-border payments for Russian entities); **21st package (Jun 2026)** adds crypto-platform bans and an option to ban crypto services from certain non-EU countries. **The "payment-agent" prohibition is directly relevant to a reseller/settlement intermediary if you touch EU rails** — structure carefully. `[CONFIRMED / exact 21st-package scope preliminary]`

## C. Company jurisdiction

| Jurisdiction | For | Against | Read |
|---|---|---|---|
| **UAE** | FATF-clean since Feb 2024; 100% foreign-ownership free zones; large Russian community; no sanctions enforcement | **Domestically restricts VPNs** (TDRA); surveillance-leaning + MLAT with US (pending ratification 2025); **banks de-risking Russian-linked owners**; no serious no-logs VPN domiciles there | **Avoid** for the brand/holding co `[CONFIRMED memo]` |
| **EU (Estonia/NL)** | reputable, good banking, e-residency (EE) | must comply with EU sanctions incl. payment-agent rules; GDPR | Viable for the holding/app-publisher entity `[ASSUMPTION]` |
| **Switzerland / Panama / BVI** | privacy-brand credibility (Proton=CH, Nord=Panama, Surfshark=BVI) | banking/payment friction varies | Good for privacy positioning `[CONFIRMED competitor pattern]` |
| **Armenia / Kazakhstan / Georgia** | near Russia; some CIS payment reach | banking de-risking from Mir sanctions; smaller | Possibly useful for the **reseller/settlement** layer, not the brand `[ASSUMPTION]` |

**Structure recommendation:** a **reputable foreign holding/publisher entity** (EU or CH/Panama/BVI) for the app + license service, with the **RUB-collection/reseller layer legally separate** (the reseller bears local collection + cross-border settlement). Do not co-mingle. Minimise US nexus to keep OFAC exposure low while relying on GL 25G as the affirmative basis. `[ASSUMPTION — get counsel]`

## D. Privacy / logging policy
- **No-logs by design** is both a trust feature and a legal shield (you can't be compelled to hand over what you don't keep). Log only what billing/abuse require (license validity, aggregate bandwidth for fair-use, not destination traffic). `[ASSUMPTION best practice]`
- **Data minimisation:** anonymous-account option; no requirement for real name/phone; store payment identity only at the reseller boundary, not in the VPN client.
- Publish a clear privacy/logging policy and a transparency stance; competitors win trust on audited no-logs (Mullvad/Proton/Windscribe). `[CONFIRMED competitor pattern]`

## E. Net legal posture
**Operable, with conditions.** The product is a lawful internet-access tool under OFAC GL 25G framing; the live risks are (1) **settlement-channel legality** (reseller/payment-agent rules), (2) **platform/IP blocking** (operational, not legal), and (3) **in-Russia footprint** (eliminate it). None are show-stoppers if you keep a clean foreign entity, no Russian presence, robust SDN/region screening, and counsel sign-off on GL 25G + the reseller structure.
