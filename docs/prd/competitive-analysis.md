# Competitive Analysis: Water & Fire Mitigation Documentation

**Date:** August 2026
**Scope:** Tools that do the job Reclaim does — capture the evidence of a water or fire mitigation job in the field and turn it into something a carrier will accept. Estimating is treated as adjacent, because it is where this category is currently being pulled.

---

## How the job-to-be-done was defined

The prior report (`market-landscape.md`) framed the category as "restoration software," which pulled in general construction ERPs and CRMs. That is the wrong frame. Reclaim does not compete for the buyer's accounting or dispatch budget.

The job is: **a technician standing in a wet or burned building has to produce a defensible record — photos, moisture readings, drying logs, affected areas, equipment placement — that survives a carrier's review, without going back to the office to do paperwork at 11pm.**

A product is in scope if it owns that moment. It is out of scope if the mitigation record is a side effect of something else it does.

### What got cut, and why

| Excluded | Reason |
|---|---|
| **ServiceTitan** | **Does not serve this market.** ServiceTitan's own industries page lists ~28 verticals — HVAC, plumbing, electrical, roofing, chimney, pest control, siding, gutters — and restoration is not among them. It is a $1.01B-revenue residential-services FSM platform ([TTM to Apr 2026](https://www.macrotrends.net/stocks/charts/TTAN/servicetitan/revenue)) at $245–500/tech/month plus $5K–50K implementation. Restoration contractors who use it are almost always roofing/exteriors shops doing storm work, and the consistent report is friction on insurance-claim workflow. It is not a competitor for this JTBD; it is a competitor for a *different* buyer who happens to share an industry label. |
| Jonas, Jobber, JobNimbus, Houzz Pro | General construction/field-service. No mitigation documentation model (no psychrometrics, no drying logs, no S500 structure). |
| Restoration ERP, Luxor, marketing CRMs | Sales and lead-gen tools. Different budget, different buyer. |

### The three layers that *are* in scope

1. **Capture layer** — owns the field moment. Encircle, DocuSketch, Cotality Mitigate, magicplan, Blade, CompanyCam. **This is Reclaim's layer.**
2. **Job-management layer that also owns capture** — Xcelerate, Albi, Cotality DASH, PSA. These absorb the capture layer as a feature and are the reason capture-only vendors get displaced as a shop grows.
3. **Estimating layer** — Xactimate/Verisk plus the AI insurgents. Structurally the destination of everything captured in layer 1, and the reason layer 1 is currently consolidating upward.

---

## Executive summary

**Five things that matter more than any individual profile:**

1. **Nobody publishes market share, and most numbers floating around are vendor claims.** There is no Gartner/IBISWorld product-level share data for restoration documentation software. Section 4 lays out every proxy I could verify and labels the confidence on each. The one hard share figure in circulation — "DASH holds ~40% among $1M+ companies" — traces to a single SEO agency blog with no methodology. I would not build a slide on it.

2. **The capture layer is collapsing into the estimating layer, fast.** Encircle acquired The Edge (ROM estimating) in Nov 2025 and shipped Encircle Scope — AI mitigation scoping straight from field data to Xactimate — in early 2026. DocuSketch sells Estimating-as-a-Service and has a 360AI engine in beta. Verisk put XactRestore inside Claude in May 2026. **Pure documentation is being commoditized into an input for an estimate.** Reclaim's optionality on estimating is not optional for very long.

3. **The best-loved product in the category is loved by the office, not the field.** Encircle is 4.8/5 on Capterra (25 reviews) and 5.0/5 on G2 (17 reviews) — and **3.81/5 across 130 ratings on the iOS App Store**. That gap is the single most actionable finding in this report. Review sites capture the buyer; the App Store captures the user. Your prior report suspected this; the numbers now confirm it.

4. **Pricing in the capture layer is high and volume-gated, not seat-gated.** Encircle is $270–650/month capped at 200/400/600 jobs *per year*. DocuSketch is $379–1,095/month plus $795 of hardware. A 3-truck shop doing 250 jobs/year is pushed to the $455 tier whether or not it needs anything in it. magicplan at ~$10–30/project is the only genuinely small-shop-priced option, and it is not restoration-native.

5. **Review volume across this entire category is tiny — often single or double digits.** Encircle: 25 Capterra reviews. Albi: 40. Xcelerate, MICA, DocuSketch: **zero** on Capterra. Blade: 5 iOS ratings. This is a category with almost no public reputational moat. Word of mouth at RIA and in franchise networks is doing all the work.

---

## 1. Capture layer — direct competitors

### Encircle
*Kitchener, Ontario · Founded 2012 · ~108 employees*

The reference product. Everyone else in the category positions against it.

**Main features**
- Photo/video/360° capture organized by room with metadata; unlimited storage
- **Hydro** — moisture readings, psychrometrics, drying logs, equipment tracking
- **Floor Plan** — sketches delivered in under 90 minutes (vendor claim, max 6 hours), exports to Xactimate as ESX
- Contents inventory and pack-out
- Digital forms (work authorizations, certificates of satisfaction), in-field payment collection
- **Encircle Edge** (acquired Nov 2025) — rough-order-of-magnitude estimates with labor plans
- **Encircle Scope** (shipped early 2026) — AI reconstructs a room-by-room IICRC-backed scope from photos, notes, moisture readings and floor plans; claims 90–95% of scope pulled from field data, then pushes to Xactimate for a first-draft estimate. Covers water, board-up, roof tarp, mold, asbestos and fire.
- Guidewire ClaimCenter integration for carrier-initiated claims

**How long around:** 14 years. Longest-running documentation-first product in the category.

**Market share:** ~3,000+ restoration companies (vendor claim). Against ~50,000 US restoration firms that is ~6% by firm count, but the realistic denominator is firms doing insurance work with 3+ trucks, where penetration is meaningfully higher. Revenue reported at ~$9.9M ARR with a $29.7M valuation ([Latka](https://getlatka.com/companies/getencircle.com)) — **self-reported data, treat as directional only.** Raised only ~$1.5–1.6M total (FedDev Ontario, Velocity); effectively bootstrapped. Won RIA Contractor's Choice "Most Outstanding Product" 2023.

**Customer sentiment**

| Source | Rating | n |
|---|---|---|
| Capterra | 4.8/5 | 25 |
| G2 | 5.0/5 | 17 |
| **iOS App Store** | **3.81/5** | **130** |

Praise: beautiful reports, real-time multi-user collaboration, customer support ("amazing and quick to assist"), Xactimate integration.

Complaints, verbatim and recurring:
- **Sync delays** — "sometimes taking an extended period of time to sync data from mobile devices to desktop/cloud server." This is the #1 complaint and it appears in every source.
- **Downtime** — "downtime where we have to wait for eternity for it to load"
- Signed documents don't reliably save in low-service areas — a serious field failure
- Desktop Hydro is weaker than mobile Hydro
- Android photo zoom worse than iOS
- Floor plan import only brings walls — no stairs, cabinets
- "Pricing is on the higher side"
- No scheduling/CRM — requires a second tool

**Pricing** (flat rate, unlimited users, unlimited storage)

| Tier | Price | Job cap |
|---|---|---|
| Small Shop | $270/mo ($3,240/yr) | up to 200 jobs/yr |
| Medium Shop | $455/mo ($5,460/yr) | up to 400 jobs/yr |
| Large Shop | $650/mo ($7,800/yr) | up to 600 jobs/yr |

Add-ons: pay-as-you-go for Floor Plan and Xactimate Sketch integration. No mandatory onboarding fee. Possible annual price increases per contract.

**Read:** The job-cap model is the exploitable seam. A 5-person shop doing 220 jobs a year pays $455/month — $5,460 — for a tool whose core value to them is photos, moisture readings and a PDF. And the App Store rating says the people actually holding the phone are not as happy as the people buying the software.

---

### DocuSketch
*Founded 2019 · Backed by Summit Partners (growth investment, Jan 2024)*

Hardware + software + human-in-the-loop service. The most operationally aggressive player.

**Main features**
- **DS1 360° camera** — a room captured in ~20 seconds
- Sketches returned as Xactimate-ready ESX and CoreLogic FML exports; claimed 1–2% measurement accuracy
- Navigable 360° walkthroughs for adjusters — kills the re-inspection trip
- **Estimating-as-a-Service** — humans write your estimate, 24-hour delivery
- **360AI Engine** (beta, May 2026) — on-site real-time estimates, aimed at removing the turnaround wait

**How long around:** 7 years. Fastest-scaling player in the category.

**Market share:** The strongest numbers of anyone here, all vendor-reported: 20,000+ restoration professionals and adjusters in North America, 40,000+ insurance claims processed monthly, 750,000+ projects to date. Named customers include ATI Restoration, Paul Davis and ServiceMaster — i.e. it has won the large national accounts. **I cannot verify these independently, but the Summit Partners investment corroborates real scale.** If anyone in the capture layer has a defensible share lead by claim volume, it is DocuSketch.

**Customer sentiment**
- **Zero reviews on Capterra.** G2 named it a property-restoration leader for two consecutive quarters, but the reviewer base skews small-business.
- **iOS app: 3.5/5 across 42 ratings** — navigation friction, zoom limitations
- Praise: replaces manual sketching entirely; removes estimator site visits
- Complaints: turnaround gap (up to 48h on standard, 7h if you pay for Express); no free trial; $795 hardware commitment up front; thin CRM integrations (PSA only — no native Encircle, JobNimbus, or AccuLynx)

**Pricing**

| Tier | 5 properties/mo | 10/mo | 20/mo |
|---|---|---|---|
| Standard | $379 | $575 | $975 |
| Express (7h turnaround) | $429 | $649 | $1,095 |

Plus: $795 field camera kit; extra sketch credits $42–55 each (≤2,500 sq ft); overnight delivery $12–20/sketch on Standard; $129 per additional office location. Estimating-as-a-Service $500–1,950/month tiered on job volume plus 0.8–1.0% overage.

**Read:** Real all-in cost for a 10-job/month shop is roughly $650/mo + $795 hardware + $500/mo if they want estimating — call it $1,150/month. That is a different price class entirely. DocuSketch is not fighting for the 5-person shop; it is fighting for the national franchise account. It does not overlap Reclaim's likely buyer much, but it sets the ceiling on what "good documentation" is assumed to look like.

---

### Cotality Mitigate (formerly MICA, by Next Gear Solutions)
*MICA acquired by Next Gear ~2019 · Next Gear acquired by CoreLogic 2021 · CoreLogic rebranded to Cotality March 2025*

The incumbent's answer, and the most purpose-built-for-water-loss product in the category.

**Main features**
- Documentation laid out to mirror the technician's actual field sequence, not an office data model
- **ANSI/IICRC S500 compliance baked into the workflow** — the strongest standards story of anyone here
- **Mitigate Scan** — iOS LiDAR floor plans with measurements, generated instantly
- Field-to-office cloud sync
- Dri-Eaz Command Hub integration for equipment telemetry
- SOC 2 Type II certified
- Sits alongside DASH (job management) in the Cotality suite

**How long around:** MICA as a product predates the 2019 Next Gear acquisition; the Mitigate rebrand is recent. Call it ~10 years of product lineage under three owners.

**Market share:** Unknown, and not separable from DASH. Cotality does not break it out and no third party does. Its distribution advantage is real, though — it ships into the DASH installed base and the carrier relationships CoreLogic already owns.

**Customer sentiment: essentially no public signal.** **Zero reviews on Capterra.** That absence is itself informative — this is sold top-down through the Cotality channel, not discovered by contractors browsing review sites. Sentiment on the parent platform (DASH) is poor and some of that halo attaches: 2.9/5 Capterra historically, recurring reports of lost photos from sync failures in poor reception, and contractors saying it stopped fitting once they moved beyond residential insurance work.

**Pricing:** Not published. Contact vendor. No free trial. Realistically bundled into a DASH conversation.

**Read:** The most credible *product* threat in the capture layer — it is the one built explicitly around S500 and the technician's sequence, which is the same design instinct Reclaim is running on. The mitigating factor is that it is trapped inside an enterprise sales motion and a parent brand contractors complain about.

---

### magicplan
*General-purpose floor plan app with a restoration vertical*

**Main features**
- Phone-based floor plan capture (manual + laser-assisted), no special hardware
- Restoration-specific: moisture readings, affected-area mapping, equipment logs, photos, drying documentation, auto-generated reports
- **Scope of work built on-site from a built-in Xactimate line-item library**, with quantities auto-calculated from the sketch; exports ESX straight into Xactimate
- Unlimited users on every plan, no square-footage limits

**How long around:** magicplan has been on the App Store since ~2010 as a floor-plan tool; the restoration/estimating vertical is a much more recent build-out.

**Market share:** Large as a floor-plan app across construction generally, negligible-to-unknown as a *restoration* platform. Not separable from search data.

**Customer sentiment:** Broadly positive as a sketching tool, and reviewers consistently recommend it for solo operators and 1–5 person mitigation teams who want iPhone capture without hardware. The recurring knock — mostly from competitors, so discount accordingly — is that it is general-purpose and thinner on insurance workflow and precision than restoration-native tools. It also requires manual scanning of the property.

**Pricing:** Free starter (2 projects). Entry ~$9.99–12.99/month. Project-based plans start at 10 new projects/month with unused credits rolling over; PRO12 ≈ $30/project ($300/mo on a 12-month commitment), PRO24 ≈ $250/mo on 24 months. Overage $40/project.

**Read:** **The most dangerous competitor to Reclaim on price.** It is the only credible tool a 2-truck shop can adopt for ~$10–300/month, and it already does sketch → Xactimate scope. Reclaim's advantage over it has to be mitigation-native depth (drying logs, psychrometrics, S500 structure, daily moisture records) and a field UX that doesn't assume the user is sketching a floor plan.

---

### Blade (Nomad Intelliware LLC)
*Copyright dates from 2016; mobile app in the field by at least early 2023*

Full-lifecycle restoration platform with genuine field documentation, from a very small vendor.

**Main features**
- Field documentation and job scoping: photos, files, floor plans, **dry logs**, equipment tracking, work-performed entry, offline support
- CRM, lead management, scheduling and dispatch
- Estimating, billing, collections; job scope flows into a priced invoice with no re-entry
- Financial tracking, dashboards, cross-location reporting
- "Embedded AI agent technology" to cut manual entry (no detail published)
- Integrations: Verisk, Xactimate, XactAnalysis, QuickBooks
- SOC 2 Type II
- Covers water, mold/asbestos abatement, lead testing, fire, flood, wind, pack-outs, rebuild, and independent adjusters

**How long around:** ~10 years as a company at most; the product has been rebranded (Nomad Intelliware is a rebrand of an earlier software effort — a 2023 App Store review still refers to the product as "Blackwater"). Effective market presence is short.

**Market share: negligible, and I'm confident about that one.** No customer count, no funding, no analyst coverage, no revenue data. **The iOS app has 5 total ratings and was last updated April 2025.** For a field-first product, an app that hasn't shipped in 16 months and has 5 lifetime ratings is a strong signal of a very small installed base.

**Customer sentiment:** No meaningful data. 5.0/5 from 5 iOS ratings; no Capterra or G2 presence. One visible review: "helped me streamline my company and be able to take on more jobs."

**Pricing:** Not published. **Priced per company/location, explicitly not per seat, per job, or per storage.** Two tiers: Core Platform (guided onboarding, small ops) and Enterprise (3+ locations, cross-location reporting, advanced permissions, custom workflows). Implementation and data migration from $2,500 one-time, optional. Third-party integrations (QuickBooks, Xactimate) carry separate signup/usage fees. 14-day free trial.

**Read:** Strategically the most interesting name on your list, because Blade is the closest thing to *what Reclaim might become* — mitigation-native, field-first, full lifecycle, no per-seat pricing — and it has almost no traction after ~10 years. That is worth understanding before assuming the positioning alone wins. My read on why: no distribution. They are not at RIA with a loud presence, not integrated into franchise networks, not funded, and not shipping mobile updates. Positioning is necessary and not sufficient in this market.

---

### CompanyCam
*Adjacent — generic contractor photo documentation*

**Main features:** GPS- and time-stamped photos auto-organized by property, photo timelines from damage through completion, 60+ integrations, unlimited storage. Premium adds AI that drafts job summaries and reports from field photos.

**How long around:** ~2015. Well established, well outside restoration specifically.

**Market share:** Large in contracting broadly. **4.7/5 across 3,200+ Capterra reviews** — two orders of magnitude more review volume than any restoration-native tool in this report. In restoration it's used as a photo layer bolted onto something else.

**Customer sentiment:** Strongly positive, and notably, the AI-drafts-your-notes feature gets specific praise — "techs who hate writing notes suddenly have notes."

**Pricing:** $19/user/mo Standard, $29/user/mo Premium.

**Read:** Not a mitigation tool — moisture readings, drying logs, equipment records and psychrometrics are all outside its model. But it is the **default fallback** for a shop that refuses to pay Encircle prices, and at $19/user it anchors what contractors think photo documentation should cost. Reclaim will be price-compared to this whether or not that's fair.

---

## 2. Job-management layer that absorbs documentation

These matter because they are how capture-layer vendors lose accounts.

### Xcelerate
*Founded 2017, Mesa AZ · Acquired by Teamfront, Sept 30 2024*

**Features:** Job management, real-time job tracking, **moisture mapping**, SOP-driven dynamic task workflows, field crew coordination, KPI tracking, CRM, multi-location reporting, estimating→invoicing.

**How long around:** 9 years. Built by former restoration contractors with 20+ years in the trade.

**Market share:** Small but distribution-rich. Reported ~$1.3M revenue, bootstrapped with no VC ([Latka](https://getlatka.com/companies/xlrestorationsoftware.com) — self-reported, treat as directional). The real asset is franchise adoption: **Restoration 1 standardized on it across 175 franchise locations**, and Lightspeed Restoration partnered similarly. Now inside Teamfront's portfolio (3,000+ customers, ~$2.2B invoicing volume across all holdings).

**Customer sentiment:** **Zero reviews on Capterra**, no G2 review base. Third-party writeups are positive on process discipline and built-in best practices; the consistent caution is that it suits companies that want prescribed workflow rather than customization. Prior reporting of a mandatory $3,600 onboarding fee and yearly contracts is worth re-verifying — it is no longer published.

**Pricing:** Not published; quote-only, sized on company size and estimate volume. Historically ~$55/user base, ~$85/user pro. No self-service trial path, which makes it hard for a very small shop to evaluate.

**Read:** The franchise-network channel is the thing to study. Winning one franchisor is worth more than winning 175 individual shops, and Xcelerate proved it with a $1.3M-revenue company.

---

### Albi (Albiware)
**Features:** Restoration-native job management, **AlbiScope moisture mapping**, drying documentation, photo capture, asset tracking, job costing, scheduling, estimating, CRM; integrates QuickBooks, Xactimate, CompanyCam, Encircle, Zapier. Marketing AI-driven analytics in 2026.

**Market share:** Growing — moved 7th → 4th in industry rankings 2023–24. No customer count published.

**Sentiment: 4.6/5 on Capterra (40 reviews)** — the largest restoration-native review base in this report. Praised as "a dependable workhorse" for water damage ops; support 4.7/5; ease of use 4.5/5. Complaints: "pricey, especially for a small company"; a substantive negative review about refund policy after cancellation; can disable but not remove unused features; mobile app "freezes up."

**Pricing:** ~$60/user/month with a **$6,000 annual minimum** — so a 2-person shop pays ~$500/month regardless. That minimum is the reason Albi doesn't reach the bottom of the market.

---

### Cotality DASH
**Features:** Job management, scheduling, equipment tracking, compliance tasks aligned to TPA/carrier SLAs, automated notifications, QuickBooks sync. Mitigate is the documentation companion.

**How long around:** ~20 years. The incumbent.

**Market share:** The only circulating figure is **"~40% among companies doing $1M+ annually"** — from [a single SEO agency blog](https://pushleads.com/restoration-company-seo/restoration-company-crm-and-software-comparison/) with no stated methodology. **I would not repeat this as fact.** What is defensible: DASH is universally described as the category incumbent and the default for insurance-heavy and TPA-program workflows.

**Sentiment:** Historically the worst-rated major platform (2.9/5 Capterra). Recurring: **lost photos from sync failures in poor reception**, aging infrastructure, contractors outgrowing it when they move into commercial work. Positives are narrow and specific: SLA compliance tasks sync cleanly with referral programs, and QuickBooks export works.

**Pricing:** ~$500/mo (5 staff, 25 projects) to $750/mo unlimited, plus $2,000 mandatory onboarding.

---

### PSA (Canam Systems)
**Features:** Restoration ERP with **the deepest standards-structured documentation of anyone here** — workflows built to IICRC S500 (water), S520 (mold), and ANSI/IICRC S800 (sewage), prompting for the specific data points each standard requires. Strong profitability and equipment-utilization dashboards.

**How long around:** In insurance restoration since 2002. 24 years.

**Market share:** **1,500+ restoration contractors across North America** (vendor claim) — the second-most-specific customer number in this report after DocuSketch.

**Sentiment:** Thin public data. Positioned for large commercial losses, complex mold, and disputed claims.

**Pricing:** Listed at $325/mo (Basic, 5 users) on Capterra and Software Advice; **not published on Canam's own site** — the pricing URL 404s. Historically $1,500 mandatory onboarding.

**Read:** PSA is the direct proof that *standards-structured documentation is a sellable wedge*. That is the same wedge Reclaim's daily humidity readings work is building toward, and PSA validates the demand while being priced and shaped for a much bigger buyer.

---

## 3. Estimating layer — where the category is heading

### Xactimate (Verisk)
Not optional. Carriers require it; XactAnalysis is how TPA assignments arrive. Every serious player in layers 1 and 2 measures itself by how cleanly it exports an ESX.

**Pricing:** Verisk does not publish rates and changes them periodically; the useful shape is three tiers — Xactimate Online (X1, cheapest), Xactimate Desktop (offline, advanced), and XactAnalysis SP (for contractors on carrier assignment programs). Historical street price ~$100–149/month. **XactAI early access is $29/user/month.**

**The move that matters:** On **May 5, 2026, Verisk shipped XactRestore as an MCP connector inside Anthropic's Claude** — contractors query researched pricing and build/iterate estimates conversationally. Verisk estimates 30 minutes to 2 hours saved per estimate. The estimating monopolist is now distributing through a general-purpose AI assistant.

### The AI insurgents
- **Encircle Scope** (early 2026) — field data → IICRC-backed scope → Xactimate draft, 90–95% auto-derived. Free trial ran to March 31, 2026.
- **LEVLR** — debuted at RIA 2025; AI flags missed or changed line items when reconciling your estimate against the adjuster's. Founded by Jeff Diem (ex-Paul Davis franchise owner, now leads Elkmont Estimates). Shipped LEVLR 3.0 and Rapid Review since.
- **Hosta AI** (MIT-affiliated) — line-item estimates generated from photos, focused on low-severity interior water damage. Aimed as much at carriers as contractors.
- **DocuSketch 360AI** — on-site real-time estimates, beta May 2026.

**Read:** Within 18 months, "photos → scope → estimate" has gone from a manual office task to the contested frontier, with the incumbent (Verisk), the category leader (Encircle), the scale player (DocuSketch), and two startups all shipping into it simultaneously. Documentation that does *not* feed a scope is on its way to being a commodity.

---

## 4. Market share: what is actually knowable

**Honest answer: there is no reliable market-share data for this category, and I am not going to invent any.** No analyst firm publishes product-level share for restoration documentation software. Every specific number below is either a vendor claim or a self-reported revenue estimate.

| Company | Best available proxy | Confidence |
|---|---|---|
| **DocuSketch** | 20,000+ professionals; 40,000 claims/month; 750,000 projects; ATI, Paul Davis, ServiceMaster as customers; Summit Partners growth investment | **Medium** — vendor claims, but PE investment corroborates scale. Probably the volume leader in capture. |
| **Encircle** | 3,000+ restoration companies; ~108 employees; ~$9.9M revenue, $29.7M valuation (Latka) | **Medium-low** — customer count is a vendor claim; Latka revenue is self-reported. Headcount is the most trustworthy signal and implies a real but mid-single-digit-millions business. |
| **PSA (Canam)** | 1,500+ restoration contractors, 24 years in market | **Low-medium** — vendor claim, no corroboration |
| **Cotality DASH** | "~40% of $1M+ companies" | **Low — do not cite.** Single SEO-blog source, no methodology. Incumbency is real; the number is not established. |
| **Xcelerate** | ~$1.3M revenue (Latka); Restoration 1 (175 locations) + Lightspeed Restoration | **Low-medium** — revenue self-reported and pre-acquisition; the franchise wins are documented in trade press |
| **Cotality Mitigate** | None. Not broken out from DASH. | **None** |
| **Blade** | No published data. 5 lifetime iOS ratings; app last updated Apr 2025. | **None on share; high confidence the base is very small.** |
| **magicplan** | Large in construction generally; restoration slice unknown | **None on the restoration slice** |
| **CompanyCam** | 3,200+ Capterra reviews | **Medium on overall scale; none on restoration specifically** |
| **ServiceTitan** | $1.01B TTM revenue — but restoration is not a listed vertical | **High on revenue; effectively zero restoration share** |

**Denominator for any share math:** ~50,000 US restoration businesses, ~75% under 20 employees, no single restoration *contractor* above 5% share. Encircle's 3,000 companies is ~6% of all firms — but the right denominator is firms doing carrier work with enough volume to buy software at all, which is a fraction of 50,000. Nobody publishes that fraction either.

**What I'd do instead of chasing a share number:** count review volume, App Store ratings, headcount, and franchise-network wins. Those are observable and they rank the field consistently — DocuSketch and Encircle at the top of capture, Albi rising in job management, Xcelerate buying distribution through franchises, Blade nowhere.

---

## 5. Sentiment patterns across the whole category

Reading every review source together, five complaints repeat across vendors regardless of price tier:

1. **Sync failure and lost photos.** Encircle ("extended period to sync," can't save signed docs in low service), DASH ("lost photos due to poor reception"), Albi ("app freezes up"). **This is the category's defining failure mode** and it is a mobile-engineering problem, not a feature problem. A tool that provably never loses a photo has a real claim to make.
2. **The buyer loves it, the technician doesn't.** Encircle 4.8 on Capterra vs 3.81 on the App Store. DocuSketch a G2 leader vs 3.5 on the App Store. Every aggregate review score in this category over-represents the office.
3. **Price floors exclude the bottom of the market.** Albi's $6,000 annual minimum, Encircle's $270 entry with a 200-job cap, DocuSketch's $795 hardware, Xcelerate and Blade and PSA and Mitigate all quote-only with no self-serve path. **A 2–5 person shop cannot self-serve into any restoration-native tool except magicplan.**
4. **Nobody covers the whole job.** Encircle users need scheduling and CRM elsewhere. DocuSketch has thin CRM integrations. CompanyCam is photos only. The 3–4 tool stack (office platform + Encircle + Xactimate + QuickBooks) is still the norm.
5. **Almost no public reputation exists.** Zero Capterra reviews for DocuSketch, Xcelerate and MICA; 25 for Encircle; 5 iOS ratings for Blade. Trust in this market is transmitted at RIA, in franchise mandates, and by word of mouth — not on review sites.

---

## 6. Pricing comparison

| Product | Entry price | Model | Onboarding | Self-serve? |
|---|---|---|---|---|
| magicplan | ~$9.99–12.99/mo | Per project (10/mo min); ~$30/project on PRO12 | None | **Yes** |
| CompanyCam | $19/user/mo | Per seat | None | **Yes** |
| Xactimate | ~$100–149/mo (unpublished) | Per seat | None | Partly |
| XactAI | $29/user/mo (early access) | Per seat | None | Limited seats |
| Encircle | $270/mo (200 jobs/yr) | Flat, unlimited users, job-capped | None | Trial available |
| PSA | $325/mo (5 users) | Tiered | ~$1,500 historically | No |
| DocuSketch | $379/mo (5 properties) + $795 hardware | Per property/mo | Hardware purchase | **No trial** |
| Albi | $60/user/mo, **$6,000/yr minimum** | Per seat + floor | None | Trial available |
| DASH | $500/mo (5 staff, 25 projects) | Tiered | $2,000 | No |
| Xcelerate | Quote only (~$55–85/user historically) | Per seat | $3,600 historically | No |
| Blade | Quote only | **Per company/location, not per seat** | $2,500+ optional | 14-day trial |
| Cotality Mitigate | Quote only | Unknown | Unknown | **No trial** |
| ServiceTitan | $245–500/tech/mo | Per tech | $5,000–50,000 | No |

---

## 7. What this means for Reclaim

**The defensible gaps, ranked by how confident I am they're real:**

1. **Field-tech UX as the actual product, not the buyer's UX.** The Capterra-vs-App-Store gap is measurable, consistent across vendors, and nobody is competing on it. This is the strongest available wedge.
2. **Reliability under bad connectivity.** Lost photos and sync stalls are the #1 complaint against both the leader and the incumbent. This is winnable with engineering rather than features, which suits a small team.
3. **Self-serve at the bottom of the market.** Every restoration-native tool requires a demo or a $270+/month commitment. magicplan is the only self-serve option and it isn't mitigation-native. A shop with 2 trucks currently has no good answer.
4. **Job-cap pricing is an exploitable seam.** Encircle's 200/400/600 job tiers punish volume rather than value. Flat or per-company pricing (Blade's instinct, though Blade never got distribution) reads as fairer to a shop with a lot of small jobs.
5. **Standards-structured documentation as a *small-shop* product.** PSA proves S500/S520/S800-shaped workflows sell; nobody has built that for the 5-person shop. The daily humidity readings work already in the codebase is on this line.

**The honest risks:**

- **Estimating is not optional for long.** Encircle Scope, DocuSketch 360AI, LEVLR, Hosta and Verisk-inside-Claude all shipped inside 18 months. Documentation that doesn't produce a scope is on a path to commodity. Reclaim's "maybe estimates too" needs to become a dated roadmap commitment.
- **Blade is the cautionary tale.** Mitigation-native, field-first, full lifecycle, no per-seat pricing, ~10 years in — and 5 iOS ratings. **Positioning did not save them; distribution did.** Xcelerate at $1.3M revenue won 175 locations in one franchise deal. Whatever the go-to-market plan is, "the product is better and cheaper" is demonstrably not sufficient in this market.
- **The Verisk gravity well.** Every competitor's headline feature is ultimately "exports to Xactimate." Reclaim will need that integration to be taken seriously, and Verisk controls the terms.

**On the prior report's framing:** the "Encircle is documentation-only, we do the full lifecycle" line is now out of date. Between The Edge (Nov 2025) and Scope (early 2026), Encircle covers documentation → ROM estimate → Xactimate scope. It still doesn't do scheduling, CRM or accounting. **The accurate version of that claim in Aug 2026 is narrower: Encircle has moved up into estimating, not sideways into operations.** Attacking them on scope breadth is now the weaker argument; attacking them on field usability, reliability and price-per-job is the stronger one.

---

## Sources

**Encircle:** [Pricing](https://www.getencircle.com/pricing/) · [Capterra](https://www.capterra.com/p/160202/Encircle/) · [Software Advice](https://www.softwareadvice.com/field-service/encircle-profile/) · [G2](https://www.g2.com/products/encircle/reviews) · [iOS App Store](https://apps.apple.com/us/app/encircle/id604527488) · [Encircle Scope](https://www.getencircle.com/scoping) · [The Edge acquisition](https://www.getencircle.com/news/encircle-acquires-the-edge) · [Crunchbase](https://www.crunchbase.com/organization/encircle-a5ab) · [Latka revenue](https://getlatka.com/companies/getencircle.com) · [PricingNow TCO](https://pricingnow.com/question/encircle-pricing/)

**DocuSketch:** [Site](https://www.docusketch.com/) · [Contractor ToolStack pricing breakdown](https://contractortoolstack.com/software/docusketch/) · [Summit Partners investment](https://www.summitpartners.com/news/docusketch-announces-a-significant-growth-investment-from-summit-partners) · [G2](https://www.g2.com/products/docusketch/reviews) · [Capterra (no reviews)](https://www.capterra.com/p/10016106/DocuSketch/)

**Blade / Nomad Intelliware:** [Product site](https://blade.nomadiw.com/) · [Pricing](https://blade.nomadiw.com/product/pricing) · [About](https://blade.nomadiw.com/company/about) · [iOS App Store](https://apps.apple.com/us/app/blade-mobile/id1531194587)

**Cotality (DASH / Mitigate / MICA):** [Mitigate](https://www.cotality.com/products/restoration-mitigate) · [Next Gear Mitigate](https://www.nextgearsolutions.com/solutions/inspection-and-scoping/mitigate/) · [MICA acquisition](https://www.nextgearsolutions.com/blog/press-releases/next-gear-solutions-acquiring-mica-software-taking-water-mitigation-job-management-next-level/) · [MICA Capterra](https://www.capterra.com/p/191110/MICA/) · [DASH G2](https://www.g2.com/products/cotality-dash/reviews)

**Xcelerate:** [Site](https://www.xlrestorationsoftware.com/about-us) · [Teamfront acquisition](https://mainsailpartners.com/teamfront-strengthens-its-commitment-to-field-services-software-founders-with-the-acquisition-of-xcelerate-restoration-job-management-software/) · [Restoration 1 adoption](https://cleanfax.com/restoration-1-adopts-xcelerate-restoration-management-software/) · [Latka revenue](https://getlatka.com/companies/xlrestorationsoftware.com) · [Capterra](https://capterra.com/p/184380/Xcelerate-Restoration/)

**Albi:** [Capterra](https://www.capterra.com/p/215149/Albi/) · [Pricing](https://albiware.com/restoration-software-pricing/)

**PSA:** [Capterra](https://www.capterra.com/p/198718/PSA-Restoration-Contractor/) · [Software Advice](https://www.softwareadvice.com/construction/psa-restoration-contractor-profile/)

**magicplan:** [Water mitigation solution](https://magicplan.app/solution/water-mitigation) · [Pricing](https://magicplan.app/pricing) · [Restoration estimating](https://magicplan.app/product/estimate)

**CompanyCam:** [Roofing Software Guide pricing](https://roofingsoftwareguide.com/guides/companycam-pricing/)

**ServiceTitan:** [Industries served](https://www.servicetitan.com/industries) · [Revenue, Macrotrends](https://www.macrotrends.net/stocks/charts/TTAN/servicetitan/revenue) · [Pricing analysis](https://projul.com/blog/servicetitan-pricing-analysis-2026/)

**Estimating / AI:** [Verisk × Anthropic Claude announcement](https://www.verisk.com/company/newsroom/verisk-brings-its-trusted-analytics-and-generative-ai-capabilities-directly-into-anthropics-claude/) · [C&R: Claude and Xactimate, headline vs reality](https://www.candrmagazine.com/claude-and-xactimate-the-headline-vs-the-reality/) · [Xactimate](https://www.xactware.com/products/xactimate.html) · [LEVLR](https://www.randrmagonline.com/articles/91329-levlrs-ai-flags-missed-or-changed-line-items-in-xactimate-estimates-helping-restorers-work-smarter) · [Hosta AI](https://startupexchange.mit.edu/startup-features/hosta-labs)

**Market context:** [pushleads 2026 buyer's guide](https://pushleads.com/restoration-company-seo/restoration-company-crm-and-software-comparison/) (source of the unverified DASH 40% figure) · [IBISWorld](https://www.ibisworld.com/united-states/industry/damage-restoration-services/6278/) · [Gitnux restoration statistics](https://gitnux.org/restoration-industry-statistics/)

---

**A note on source quality:** a large share of the "top 10 restoration software 2026" pages that dominate these search results (gitnux, wifitalents, zipdo, worldmetrics) are AI-generated SEO content with fabricated-looking product entries. Nothing in this report rests on them. Where a claim comes from a vendor or a single low-quality source, I've said so inline.
