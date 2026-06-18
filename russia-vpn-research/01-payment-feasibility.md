# 01 — Payment Feasibility (THE GATING ANALYSIS)

**Central question:** How can a user *inside Russia* pay with a practical Russian method, while a *non-Russian company* receives settlement *outside Russia*, legally and compliantly?

**One-paragraph answer.** You cannot square this with any mainstream Western processor or merchant-of-record — they are all closed to Russia. You also cannot, in practice, collect ordinary Russian payment methods (SBP, Russian cards) *directly* into a foreign bank account, because those rails terminate at Russian-licensed PSPs that settle in rubles to Russian accounts. The architecture that actually works — used by Windscribe and the entire Telegram-bot VPN economy — is to **sell activation codes wholesale to a reseller/partner who collects rubles locally and settles to you abroad under contract.** The app itself only redeems codes, which also keeps you clean with Apple/Google.

---

## 1. The hard constraints (confirmed facts)

| Fact | Status | Source |
|---|---|---|
| Visa & Mastercard suspended Russian operations March 2022; Russian-bank-issued Visa/MC work **only inside Russia**, and foreign-issued Visa/MC do **not** work in Russia. | `[CONFIRMED]` | iz.ru 2025-08-01; Mastercard press 2022 |
| Mir (domestic system, NSPK operator) was **sanctioned by OFAC on 23 Feb 2024**; Armenia/Kazakhstan/Kyrgyzstan banks largely **stopped accepting Mir in 2024**; international acceptance has collapsed. | `[CONFIRMED]` | rferl.org; civilnet.am; interfax |
| **Stripe** does not support users in Russia and does not process Mir / Russian-issued cards. | `[CONFIRMED]` | support.stripe.com sanctions page |
| **PayPal** suspended all Russian services March 2022 (incl. Xoom); still withdrawn. | `[CONFIRMED]` | CNBC 2022; PaymentsDive |
| **Paddle** blocks Russia/Belarus at checkout; Russia not in supported-countries list. **FastSpring** does not accept Russian payments. | `[CONFIRMED Paddle]` / `[CONFIRMED-via-search FastSpring]` | paddle.com/help/legal/sanctions; supportedcountries.com |
| **Lemon Squeezy** (a MoR) — Russia not clearly in supported list. | `[UNKNOWN]` | docs.lemonsqueezy.com |
| April 2026: Russia's Digital Development Ministry ordered telecoms to **block phone-billing payments for Apple services**, explicitly to stop VPNs being bought via Apple. | `[CONFIRMED]` | Novaya Gazeta Europe 2026-03-31; reporting Apr 2026 |
| Russian PSPs that *do* work domestically — **YooKassa (Sberbank-owned)**, **CloudPayments (T-Bank/Tinkoff group)**, **Robokassa**, PayMaster, Platega — support cards, **SBP** (Faster Payments QR), SberPay, e-wallets. They settle **to Russian bank accounts in RUB**. | `[CONFIRMED]` | yookassa.ru; 3snet.info; merginit |

**Implication.** Options that depend on a foreign company *directly* acquiring Russian instruments (Option A "direct Russian-card checkout settling abroad") and the **merchant-of-record route (Option D)** are effectively **dead** for Russian-issued instruments. They survive only for *foreign-issued* cards (Option E).

---

## 2. Options A–F — verdicts

### Option A — Direct website checkout with Russian cards → settle abroad. ❌ Not viable
No Western acquirer will board a foreign merchant to accept Russian-issued Visa/MC/Mir, and Mir carries secondary-sanctions risk. To touch SBP/Russian cards you must integrate a Russian PSP (YooKassa/CloudPayments), which settles in RUB to a Russian account — i.e. you'd need a Russian legal entity, which defeats "company receives funds abroad." `[CONFIRMED]`

### Option B — Reseller / voucher / activation-code. ✅ **RECOMMENDED (primary)**
This is the proven model.
- **Live precedent:** Windscribe's own site directs Russian users to authorised reseller **VPNPay**: user pays with a Russian method (SBP / Russian card), receives a **voucher/activation code immediately**, and redeems it in the Windscribe account `[CONFIRMED — windscribe.com/blog/buy-windscribe-in-russia]`.
- **How settlement-abroad works:** the *reseller* (often a Russian-resident individual/SP or a CIS entity) collects rubles locally via its own Russian PSP, and pays you **wholesale** for blocks of codes through whatever legal cross-border channel it can operate (its compliance burden, set in your contract). You, the foreign company, simply sell digital codes B2B to the reseller. `[ASSUMPTION — mechanism inferred from the model; exact settlement leg = UNKNOWN per partner]`
- **App-store fit:** app only has an "enter code" flow → no in-app payment → cleanest possible posture for Apple 3.1.1 / Play Billing (see `02`). `[CONFIRMED reasoning]`
- **Margins:** resellers/code-shops typically take **15–40%**. `[ASSUMPTION — typical digital-goods reseller range; verify]`
- **Risks:** code theft/resale, reseller default, reseller's own settlement legality, refund handling. Mitigate with single-use codes bound to account on first redemption, server-side revocation, batch reconciliation, and reseller escrow/prepayment.

### Option C — Telegram-bot payment channel. ✅ **RECOMMENDED (acquisition layer on top of B)**
- Telegram-bot VPN selling is a **mature ecosystem** (open-source panels like Marzban + sales bots such as `botmirzapanel`; many "VPN bot" directories) `[CONFIRMED]`.
- Bots integrate Russian PSPs (YooKassa, CloudPayments, Robokassa, Unitpay, Freekassa, Lava, **SBP**) and hand back an activation code / config. `[CONFIRMED that this is done; per-provider VPN-ToS = UNKNOWN]`
- **Same settlement caveat as B:** these PSPs settle to Russian accounts → you still need the reseller/partner layer to get money abroad, *or* a Russian sub. Telegram Stars / official Telegram Payments are constrained for Russian users (Apple-billing block, Apr 2026). `[CONFIRMED constraint]`
- **Trust/fraud:** bot scams are common; brand the official bot and link it from the app's website (not from inside the iOS app). `[ASSUMPTION]`

### Option D — Merchant-of-record. ❌ Not viable for Russian instruments
Paddle/FastSpring block Russia `[CONFIRMED]`. An MoR removes *your* tax/compliance burden but cannot conjure a Russian-card rail that Western processors refuse. Usable only for foreign-card buyers (then it overlaps Option E).

### Option E — Foreign-card-only. ✅ **RECOMMENDED (backup / MVP validation)**
- Fully legal and simple: standard Stripe/Paddle checkout; many Russians hold cards issued by banks in **Kazakhstan, Armenia, Georgia, Kyrgyzstan, UAE, EU** opened specifically to pay abroad, plus the diaspora.
- **TAM is the catch:** only a minority of in-Russia users hold a working foreign card. Good enough to validate paid conversion and pricing; **not** a mass-market base. `[ASSUMPTION — share of users with foreign cards = UNKNOWN, needs sizing]`
- Cardholder being a Russian national is **not itself prohibited** (absent SDN status / embargoed-region residence). `[CONFIRMED reasoning, per sanctions memo]`

### Option F — Gift cards / prepaid codes. ✅ (a packaging of B)
Same engine as the voucher system: generate 1-/3-/12-month single-use codes, distribute via resellers, marketplaces, communities. Controls = single-use binding, server revocation, reseller commission tracking. App-store-safe (redeem-only). `[CONFIRMED model]`

---

## 3. Provider / channel matrix

| Channel | Russian methods it reaches | Settlement to foreign co.? | VPN allowed? | Recurring? | Verdict |
|---|---|---|---|---|---|
| Stripe / PayPal (direct) | none for RU-issued | n/a (RU closed) | — | — | ❌ closed to RU |
| Paddle / FastSpring (MoR) | foreign cards only | yes (to you) | typically yes for software; **VPN check needed** | yes | ⚠️ foreign-card only |
| YooKassa (Sberbank) | cards, **SBP**, SberPay, wallets | **RUB to RU bank only** | `[UNKNOWN — ToS]` | yes | RU-entity only |
| CloudPayments (T-Bank) | cards, SBP, wallets | **RUB to RU bank only** | `[UNKNOWN]` | yes | RU-entity only |
| Robokassa / Unitpay / Lava / Freekassa | cards, SBP, wallets | RU/CIS | `[UNKNOWN]` | varies | reseller/bot layer |
| **Reseller / voucher (VPNPay-style)** | **everything the reseller supports (SBP, RU cards)** | **yes — wholesale code sale** | the model exists precisely for VPNs | yes (re-buy code) | ✅ **primary** |
| Telegram bot (+ RU PSP) | SBP, RU cards, wallets | via reseller layer | de-facto yes | yes | ✅ acquisition |
| Crypto (USDT/BTC) | — | yes | yes | manual | ⚠️ **excluded as primary** — high sanctions/UX cost; competitor/fallback only |

> **Crypto** is deliberately kept off the primary path per the brief. Context: enforcement is hot (Garantex dismantled Mar 2025; OFAC sanctioned successors Grinex/Exved/A7A5 in Aug 2025; Tether freezes OFAC-flagged USDT), and EU 20th/21st packages (2026) ban more crypto rails. Offer it only as an optional fallback, screened with blockchain analytics. `[CONFIRMED enforcement context]`

---

## 4. Recommended payment architecture

```
            ┌─────────────── In Russia ───────────────┐        ┌──── Outside Russia ────┐
 User ──RUB──▶ Reseller / Telegram bot ──issues──▶ Activation  │  License service        │
 (SBP, RU card)   (collects via RU PSP)            CODE ───────▶  validates + activates  │
                         │                                       │  (your foreign entity) │
                         └────── wholesale code purchase ($$ out of RU, contractually) ───┘
```

- **Decouple payment from the VPN client.** The app knows only: *account + valid license?* Any channel (reseller, bot, foreign-card web checkout, gift card) activates the same license system. This is also in the MVP architecture (`08`).
- **Primary:** reseller/voucher (B) + Telegram-bot acquisition (C).
- **Backup:** foreign-card web checkout (E) via Stripe/Paddle for diaspora + foreign-card holders.
- **Never** put a payment UI inside the iOS app; keep purchase on web/bot/reseller and only *redeem* in-app.

## 5. Compliance guardrails (every option)
- Screen customers/resellers against **OFAC SDN + EU/UK lists and the 50% rule**; **geo-block comprehensively embargoed regions** (Crimea, Donetsk, Luhansk, Kherson, Zaporizhzhia). `[CONFIRMED legal basis]`
- Ordinary Russian residence is **not** a sanctioned status; **OFAC GL 25G (Oct 2024)** authorises internet-communications services to Russia — your positive footing (confirm VPN coverage with counsel). `[CONFIRMED / VPN-naming UNKNOWN]`
- Minimise US nexus if you want to stay outside OFAC reach: avoid USD clearing and US rails where practical. `[CONFIRMED nexus rule]`
- Put settlement-legality obligations on the reseller **in the contract**, and keep KYB on resellers. `[ASSUMPTION best practice]`

## 6. Must-verify before committing (payment)
1. **A reseller/partner that will settle to your foreign entity** — identity, margin, settlement mechanism, KYB. *(highest priority)* `[UNKNOWN]`
2. Whether any **CIS PSP/acquirer (Armenia/Kazakhstan/Georgia/Kyrgyzstan)** will board a non-resident digital-services merchant and reach Russian buyers — reportedly hard; verify case-by-case. `[UNKNOWN]`
3. Each RU PSP's **ToS stance on VPN** merchant category. `[UNKNOWN]`
4. Counsel confirmation that the **code-redeem-only** flow satisfies Apple 3.1.1 and Play policy. `[UNKNOWN]`
5. Actual **share of target users with a usable foreign card** (sizes the backup channel). `[UNKNOWN]`
