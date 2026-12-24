# Onboarding, first plan and privacy for a budgeting app (research to 24 December 2026)

**Evidence tags.** [A] peer-reviewed experiment, meta-analysis or primary legal text. [B] peer-reviewed but observational or small, or a working paper / non-profit research summary. [C] press, law-firm or third-party review. [V] vendor's own statement (describes the product; not proof that it works). "(snippet)" = seen only in a search-result summary because the page refused automated reading or was not opened; verify before quoting. "(abstract)" = only the abstract was read.

**Coverage limits.** Web search stopped part-way (usage limit), so several topics were completed from scholarly abstracts and pages already located. No app was installed: every onboarding description comes from documentation, not from observing screens.

## 1. How do existing apps onboard and produce the first plan?

### Takeaway
Linked-account apps build the first budget from 3–6 months of history; without linked accounts, the closest documented precedent is YNAB web, which asks a few questions about what the user spends on and then creates categories and targets. I found no documented app that builds amounts from household composition or children, and support for payday cycles is uneven.

### Cited Findings

**Comparison (documentation only)**

| App | First plan | Period / payday | Irregular income | Mid-period start |
|---|---|---|---|---|
| YNAB | History if linked; questions on web | Assign money on hand until next pay | Budget only money already received | Explicit guide |
| Monarch | Auto-filled from 6-month average | Not confirmed | Not confirmed | Not found |
| Copilot | From history | Not confirmed | Budget not tied to income | Not found |
| Rocket Money | 3 steps: income, bills, budgets | Monthly | Not found | Not found |
| PocketGuard | Bills + income, one leftover number | Not confirmed | Side income not treated as recurring | Not found |
| EveryDollar | "Answer a few questions" | Paycheck Planning (Premium) | Plan on lowest month | Not found |
| Goodbudget | Built by hand | Configurable; monthly from the 1st recommended | One-month cushion | Explicit guide |
| Cleo | Income, bills, spend limit | Paycheck or monthly | Not found | Not found |
| Emma | Built around a period | Widest payday options found | "First day of month" fallback | Period change is retroactive |

**YNAB**
- [V] Web: "After you answer a few questions about what you spend money on, YNAB will create categories and targets for you." iOS/Android: if accounts are linked and there is enough data, average monthly spending in common categories creates categories and targets — [YNAB Getting Started](https://support.ynab.com/en_us/getting-started-with-ynab-BJBFUjkUGg.md)
- [V] The mobile analysis covers 90 days, happens only for the first plan, and only where a category has enough data; targets stay editable — [YNAB automatic targets](https://support.ynab.com/en_us/does-ynab-create-targets-automatically-HJ4k1nBWfg.md)
- [V] Everyone gets a starter set of categories and groups at sign-up — [YNAB Categories](https://support.ynab.com/en_us/getting-started-categories-in-ynab-rkWG3rp6x.md)
- [V] Mid-month: no need to wait for the 1st. Assign money by asking what it must do "before I'm paid again"; bills already paid need not be recorded; "snooze" a target already met this month. Weekly targets do not ask for past weeks, monthly targets do — [YNAB mid-month guide](https://support.ynab.com/en_us/starting-ynab-in-the-middle-of-the-month-a-guide-rJH96acA9.md)
- [V] Irregular income: YNAB argues against forecasting and for planning only money already in hand — [YNAB irregular income guide](https://www.ynab.com/guide/irregular-income)
- [V] "Fresh Start" lets a user who fell behind restart as of today and keep categories, targets and accounts — [YNAB Getting Started](https://support.ynab.com/en_us/getting-started-with-ynab-BJBFUjkUGg.md)

**Other international apps**
- [V] Monarch fills the first budget with the average of the last six months per category; its default "Flex" method sorts spending into Fixed, Non-monthly and Flexible and tracks one flexible number (snippet) — [Monarch help](https://help.monarch.com/hc/en-us/articles/360048883631-Creating-Your-Budget-in-Monarch)
- [V] Copilot: connect accounts first; imported history yields suggested categories, an initial budget and detected income. It does not tie total budget to income. US only. A subscription choice comes during onboarding — [Copilot quick start](https://help.copilot.money/en/articles/11157550-quick-start-guide)
- [V] Rocket Money: Step 1 monthly income (estimated from transactions, slider-adjustable), Step 2 confirm detected bills, Step 3 add recommended category budgets. "View Transactions" shows how each estimate was made. Budgets are Premium — [Rocket Money help](https://help.rocketmoney.com/en/articles/2649810-creating-a-budget)
- [V] PocketGuard treats bills and paychecks as the core of the budget; side income is not treated as recurring (snippet) — [PocketGuard help](https://pocketguard.com/help/recurring-income/).
- [V] EveryDollar's publisher says the app asks a few questions and builds a personalised plan (snippet); for irregular income it advises budgeting on the **lowest** recent month, essentials first, adjusting at each paycheck — [Ramsey irregular income](https://www.ramseysolutions.com/budgeting/how-to-budget-an-irregular-income)
- [V] EveryDollar Paycheck Planning (Premium, since Oct 2022) places income and expenses on dates to show whether cash covers each bill; aimed at people paid twice a month or more, or irregularly — [Paycheck Planning](https://www.ramseysolutions.com/money/everydollar/updates/paycheck-planning)
- [V] Goodbudget: choose a period (monthly from the 1st recommended for most), create envelopes from past spending or income, then a "reality check" that the total does not exceed income. Annual envelopes spread yearly costs, e.g. $600 → $50 a month — [Goodbudget Step 1](https://goodbudget.com/help/getting-started-guide/step-1-add-envelopes/) (page dated 2020)
- [V] Goodbudget mid-month: either start from the **last paycheck** and enter transactions since then, or start from the current balance — [Goodbudget mid-month](https://goodbudget.com/?p=12623) (dated 2020)
- [V] Goodbudget variable income: pool income and work toward a one-month cushion, filling priority envelopes needed before the next pay — [Goodbudget variable incomes](https://goodbudget.com/?p=12586) (dated 2020)
- [V] Cleo: paycheck budget for a single income, monthly budget for more than one; shows a daily spend limit excluding bills, set by the user or suggested from recent spending (snippet) — [Cleo budget FAQ](https://faqs.meetcleo.com/en/articles/5850537-budget-faqs)
- [V] Emma: period options include fixed date, variable date (e.g. 4th Friday), last or Nth-last working day, twice monthly, every 4 or 2 weeks, weekly. User picks working day before/after when payday falls on a weekend. One budget follows one period, based on the main income; "First day of the month" is the fallback for variable pay dates. Changing the period changes past, current and future budgets. Early pay: keep the usual period. Sub-monthly periods are paid — [Emma period help](https://help.emma-app.com/en/article/what-is-a-period-in-emma-o5u7bx)

**Indonesia and region**
- [V] Money Lover: multiple wallets (family, work, personal), multiple budgets, spending limits, recurring transactions. No onboarding flow or auto-generated plan is described — [Google Play, Money Lover](https://play.google.com/store/apps/details?id=com.bookmark.money&hl=id)
- [V] Money Manager (Realbyte): budget vs spending charts and an option to change the start date ("Mengubah tanggal mulai"); no plan generation described — [Google Play, Money Manager](https://play.google.com/store/apps/details?id=com.realbyteapps.moneymanagerfree&hl=id)
- [C] Sribuu: user-set budgets by week, month or year with near-limit alerts; Finansialku: financial-plan feature for goals such as education or holidays (both from snippets of Indonesian app round-ups, some from 2022) — [Orami](https://www.orami.co.id/magazine/aplikasi-pengatur-keuangan), [Fortune IDN](https://www.fortuneidn.com/tech/7-rekomendasi-aplikasi-pengelolaan-keuangan-ini-daftarnya-00-65c21-4b2qm8)
- [V] Bank Jago markets salary auto-budgeting that splits money across Kantong (page updated May 2026; steps not readable) — [Jago auto-budgeting](https://www.jago.com/en/blog/how-to-manage-monthly-salary-automatically-auto-budgeting). Kantong links to Bibit (snippet) — [Jago–Bibit FAQ](https://jago.com/en/jago/support/faq/bagaimana-menghubungkan-bibit-ke-jago). More than 40 million Kantong existed at end-December 2025 (company figure, snippet) — [BCA Sekuritas](https://bcasekuritas.co.id/latest-news/news/bank-jago-catat-adopsi-fitur-kantong-aplikasi-banking-capai-40-juta)

### Inferences
- An app with no transaction history cannot copy the "average of past months" approach. It needs a few facts, clearly labelled estimates, then correction with real entries.
- Two good patterns for a mid-period start: "from today to next payday with money on hand" (YNAB) and "from the last payday plus catch-up entries" (Goodbudget). The first needs less work and suits a manual-entry app. Bills already paid should be marked as paid, not budgeted again.
- Showing how each number was derived (Rocket Money's "View Transactions") maps to a "from your answer" / "estimate" label on each line.
- Household-based first plans look like an unfilled gap, but absence from documentation is not proof that no app does it.

### Gaps
- PocketGuard's fit for irregular income: a search summary attributed criticism to an unnamed third-party review, so it is left out of the findings.
- Exact screen counts and question wording for every app; needs hands-on testing or recorded walkthroughs.
- Whether Monarch, Copilot, EveryDollar or others ask about household or children in sign-up.
- Current onboarding, payday support and even availability of Sribuu and Finansialku in December 2026. Neither appeared among the first results of a quick Play Store search, which proves nothing about availability.

## 2. Length, drop-off, sensitive questions, skipping, defaults

### Takeaway
Shorter and simpler forms are supported by evidence; a plain progress bar is not. Explaining why income is asked is plausible but weakly proven. Defaults are powerful, so the app is responsible for the amounts it pre-fills. Nearly all of this comes from surveys, not budgeting-app onboarding.

### Cited Findings
- [A] Meta-analysis of 32 randomised experiments: a constant progress indicator does not significantly reduce drop-off. Indicators that move fast at first then slow reduce it; slow-then-fast increase it (abstract) — [Villar et al. 2013](https://doi.org/10.1177/0894439313497468)
- [B] Meta-analysis of mobile web surveys (14 studies, 39 samples): mobile-optimised layout, shorter length, less complex design and more reminders lower break-off. No effect found for stating the expected duration, incentives, or allowing questions to be skipped (abstract) — [Mavletova & Couper 2015](https://doi.org/10.5334/bar.f)
- [A] Answer quality is lower when the same question is placed at the end of a web questionnaire rather than the beginning (abstract) — [Sociological Methods & Research 2021](https://doi.org/10.1177/0049124120986207)
- [B] Income had the highest non-response of any European Social Survey question, reaching 20–40% in 2018 in several countries. Causes are both "don't know" (hard to work out) and refusal (sensitivity) (snippet) — [Jabkowski & Piekut](https://ojs.ub.uni-konstanz.de/srm/article/view/8117/7356)
- [B] Explaining why demographic questions are asked: intended refusal of the income question 35.2% without vs 20% with an explanation. **Not statistically significant**; n = 99, stated intentions only, low-income US sample — [Lor et al. 2017](https://pmc.ncbi.nlm.nih.gov/articles/PMC5844486)
- [B] Follow-up brackets ("above or below X?") are an established way to cut missing income answers (abstract) — [Survey Practice 2010](https://doi.org/10.29115/sp-2010-0014); they can introduce anchoring bias (abstract) — [Anchoring Bias and Covariate Nonresponse, 2003, RePEc listing](https://api.openalex.org/works?search=Anchoring%20Bias%20and%20Covariate%20Nonresponse)
- [A] Defaults: meta-analysis of 58 studies (n = 73,675), d = 0.68 (95% CI 0.53–0.83). Stronger in consumer domains and when seen as a recommendation or as the status quo; two studies showed negative effects (abstract) — [Jachimowicz et al. 2019](https://doi.org/10.1017/bpp.2018.43)
- [A] Starting at a temporal landmark (new week, month, birthday) raises goal pursuit (abstract) — [Dai et al. 2014](https://doi.org/10.1287/mnsc.2014.1901)
- [B] In a Chinese expense-tracking app, people more often start at the beginning of a week, month or year, and those starting at month or year starts keep tracking longer. Observational, so selection is possible (abstract) — [JFCP 2026](https://doi.org/10.1891/jfcp-2025-0075)
- [B] A study of why people stop using tracking tools, including financial ones (193 surveyed, 12 interviewed), identifies six reasons for stopping; the abstract does not list them — [Epstein et al. 2016](https://doi.org/10.1145/2858036.2858045)

### Inferences
- Ask only what changes the plan. A workable order, easy to sensitive: goal for this month → who shares the money (including children by age band) → how and when income arrives → income amount → fixed bills and debt payments → what is unusual this month → review the plan. This order is a design judgement, not a tested sequence.
- Give one line of reason beside each sensitive question ("Dipakai untuk menghitung sisa sampai gajian"). It is cheap and also serves the legal duty to inform (section 5), even though proof of a completion gain is weak.
- Accept rounded or bracketed income with "belum yakin". Avoid example amounts in the field, which can anchor.
- Save each answer as it is given and let people resume. I found no experiment on this; treat it as good practice and measure it.
- Skipping: evidence says it does not cut abandonment by itself. Its value is consent and dignity. A skipped answer should yield a more cautious, visibly less certain plan.
- Because defaults carry authority, pre-filled amounts need a source, an edit control and an explicit confirmation.
- Do not push people to wait for payday. Start now, and use the first payday as a "fresh start" to rebuild the plan.

### Gaps
- No independent drop-off figures for budgeting-app onboarding were found; benchmark searches were cut off. Do not cite an industry percentage.
- No CFPB, FCA, MAS or BIT trial on onboarding questions was found. The BIT/MaPS search returned payroll-saving and prize-saving work, not budgeting onboarding.
- No Indonesian experiment on willingness to disclose income, debt or marital status.

## 3. Do budgets work, and how should a first plan compensate for bad estimates?

### Takeaway
Budgets can lower spending even when exceeded, but effects on overall finances are mixed. People reliably underestimate, mostly through unusual expenses; a prompt about what is different this month plus a visible reserve is the best-supported correction. Precise "money left" displays can encourage spending late in the period.

### Cited Findings

**Effectiveness**
- [A] UK app data, a Canadian credit-union field experiment and a US diary study: budgets are "wildly optimistic" and compliance is weak, yet spending falls and stays lower six months later. Impulsive people set lower budgets rather than spend more (abstract) — [Lukas & Howard, JCR](https://doi.org/10.1093/jcr/ucac024)
- [B] Contrary evidence: 9,035 Clarity Money users randomised to information, one-number budget or category budget. Budgeting raised engagement, but no overall positive or negative financial effect (snippet; site unreachable) — [Common Cents Lab](https://case-studies.advanced-hindsight.com/case-studies/GfCI1P8I/clarity-money-budgeting-experiment)
- [A] RCT of four money apps in a Northern Ireland credit union: users more likely to track income and spending and more resilient to a shock (abstract) — [European Journal of Finance 2019](https://doi.org/10.1080/1351847x.2019.1639526)
- [B] A budget-recording app for youth in Peru did not build budgeting habits (snippet) — [IDB](https://publications.iadb.org/en/can-budget-recording-tool-teach-financial-skills-youth-experimental-evidence-financial-diaries)
- [A] People who wrote down their *own* saving strategies spent on average $228 less that month than controls (n = 377); expert-supplied strategies had no significant effect (abstract) — [JESP 2021](https://doi.org/10.1016/j.jesp.2021.104189)

**Estimation error**
- [A] Credit-union members (187 completers) underpredicted monthly spending by 15.5% ($2,277 predicted vs $2,694 actual); 63.2% underpredicted — [Howard et al. 2022, JMR](https://research-repository.st-andrews.ac.uk/bitstream/10023/24931/1/Howard_2022_JMR_ExpensePredictionBias_CC.pdf)
- [A] Same paper, UK app field study: next-week online shopping underpredicted by 32.2%, groceries by 21.8%. Asking for "at least one reason" why the week might differ from typical cut the online error to 2.2%, but did **not** significantly improve groceries (16.1%) — [Howard et al. 2022](https://research-repository.st-andrews.ac.uk/bitstream/10023/24931/1/Howard_2022_JMR_ExpensePredictionBias_CC.pdf)
- [A] People predict ordinary spending fairly well but underestimate and overspend on exceptional items, treating each as one-off (abstract) — [Sussman & Alter 2012](https://doi.org/10.1086/665833)
- [B] First-month underestimates averaged $66 in discretionary categories vs $23 in bills. Asking what one is *likely* to spend, not what one *should* spend, reduces the gap — [Financial Health Network 2023](https://finhealthnetwork.org/wp-content/uploads/2023/12/BE-Guide-Tools-to-Manage-Spending-2023.pdf)

**Period, display, categories, goals**
- [B] SNAP food-benefit users shown a suggested weekly budget reached 80% of their balance after 11 days vs 9 (randomised; snippet) — [Scientific American, by the researchers](https://www.scientificamerican.com/blog/observations/helping-recipients-of-food-assistance-use-their-benefits-wisely/)
- [B] Three longitudinal studies and two lab experiments: exact budget feedback raised late-period spending when money remained (study 1: about $40 over budget, n = 221 analysed). Rollover reminders, less precise feedback, flexible budgets and shorter windows reduced the effect — [Ghosh & Huang, TFI report](https://cepr.org/system/files/2022-08/Dynamic%20Budget%20Monitoring%20-%20When%20Access%20to%20Budget%20Feedback%20Leads%20to%20Increase%20in%20Spending%20-%20Anastasiya%20Pocheptsova%20Ghosh%20&%20Liang%20Huang.pdf)
- [A] Being paid more often raises spending because people feel wealthier (data on over 30,000 consumers plus lab studies; abstract) — [JCR 2021](https://doi.org/10.1093/jcr/ucab052)
- [B] Category granularity is unresolved: smaller mental accounts reduced spending in one study, while splitting a budget into subcategories led to more overspending in another — [Financial Health Network 2023](https://finhealthnetwork.org/wp-content/uploads/2023/12/BE-Guide-Tools-to-Manage-Spending-2023.pdf)
- [B] The same guide warns that push notifications about budget status may lead some people to raise the budget rather than spend less — [Financial Health Network 2023](https://finhealthnetwork.org/wp-content/uploads/2023/12/BE-Guide-Tools-to-Manage-Spending-2023.pdf)
- [A] Goals with an explicit "emergency reserve" are preferred and can increase persistence (abstract) — [Sharif & Shu 2017](https://doi.org/10.1509/jmr.15.0231). The Financial Health Network notes this had **not** been tested for budget categories — [FHN 2023](https://finhealthnetwork.org/wp-content/uploads/2023/12/BE-Guide-Tools-to-Manage-Spending-2023.pdf)
- [A] Low-income households saved more when earmarked money was split in two and when a visual goal reminder was present (abstract) — [Soman & Cheema 2011](https://doi.org/10.1509/jmkr.48.spl.s14). The setting was labourers in rural India, with children's photos as the reminder (snippet) — [paper PDF](https://www.russellsage.org/sites/default/files/u137/jmr-C-s014-s021-online.pdf)
- [A] Saving reminders at three banks increased goal attainment; those naming both the goal and the incentive worked best (abstract) — [Karlan et al.](https://doi.org/10.1257/rct.1350)

### Inferences
- Closing a 15.5% underprediction means raising the estimate by about 18% (2,694 / 2,277). Use this as a sense check for a "Tak terduga" line, not as an Indonesian constant: the sample was Canadian credit-union members. Apply it to variable spending only, never to known bills.
- Ask "Kira-kira berapa yang biasanya terpakai?", not "Berapa yang seharusnya?". Then ask "Apa yang beda bulan ini?" with local prompts (kondangan, uang sekolah, servis motor, mudik, THR). The local examples are my suggestion, untested.
- Show the reserve as its own line. A hidden buffer would make the numbers look wrong.
- Plan payday to payday, and show weekly allowances for flexible spending. The weekly benefit is shown for food benefits, not for whole-household budgets.
- For safe-to-spend, pair the amount with what the remainder is for ("sisa pindah ke periode berikut / tabungan"). Rounding or a status range may help, but must not hide the exact figure when asked for.
- Start with few categories (essentials, bills, flexible, irregular, goal) and allow detail later. This is a simplicity choice; evidence on granularity conflicts.
- Treat month one as a calibration month: short weekly check, move money between lines without blame, then propose month two from actual entries.

### Gaps
- No trial comparing a payday-cycle budget with a calendar-month budget was found.
- No Indonesian measurement of spending underestimation was found.
- Most findings are from North America or the UK, often with incomes and card use unlike many Indonesian households.

## 4. Pick a persona, or infer from facts?

### Takeaway
No head-to-head evidence was found. Reasoning favours asking a few facts and deriving the plan from them, with any persona name used only as an editable summary, never as the input.

### Cited Findings
- [A] In a six-wave experiment, engaged or newlywed couples assigned to a joint account kept stronger relationship quality over two years than those keeping separate accounts or given no instruction (abstract) — [Olson et al. 2023, JCR](https://doi.org/10.1093/jcr/ucad020). It measured relationship quality among newlyweds, so it does not show that every couple should pool money.
- [B] In a 34-person experiment, personas helped *designers and analysts* identify user types faster and more accurately than analytics (abstract) — [CHI 2020](https://doi.org/10.1145/3313831.3376770). This supports personas as an internal tool, not as a question to users.
- [B] Work with caregivers and health professionals (n = 10) examined how generated personas can carry stereotypes and oversimplify a group (abstract) — [DIS 2026](https://doi.org/10.1145/3800645.3812894)
- [A] PP 33/2026 Art. 31 requires controllers to ensure processing is not discriminatory — [PP 33/2026 text](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [V] Emma binds a budget to the main income where incomes arrive on different cycles, which shows the limits of one budget per household — [Emma period help](https://help.emma-app.com/en/article/what-is-a-period-in-emma-o5u7bx)

### Inferences
- A persona list forces overlap: a divorced freelancer who supports a parent and shares a child's costs fits several labels. The plan depends on money facts: how many people depend on this income, how many incomes, how regular, whose bills.
- **Marital status is not needed.** Ask "Siapa saja yang dibiayai dari uang ini?" (saya, pasangan, anak, orang tua, saudara) and "Uang ini diatur sendiri atau bersama?". This covers single parents, widowed and divorced users, childless couples and the sandwich generation without a label, and collects less data.
- Allow part-time or shared child costs, and child support received or paid as ordinary income or bill lines, without asking why.
- Do not suggest education saving or having children to people who list no children, and do not assume a two-parent home, a male earner, or that a partner can see the plan.
- Do not pre-set joint finances. Ask, and keep one person's figures private from the other by default.
- Show the logic, e.g. "Karena ada 2 anak usia sekolah, kami sisihkan pos sekolah", with a way to correct the fact.
- Low-income case: if essentials exceed income, say so and show the gap and order of priority. Do not output a plan with a savings target that cannot work.

### Gaps
- No study found on persona self-selection vs fact-based inference in personal finance apps.
- No qualitative research found on single-parent, widowed or divorced users of budgeting apps in Indonesia; worth five to eight interviews.

## 5. Privacy: UU PDP 27/2022 and PP 33/2026

### Takeaway
Personal financial data and children's data are both "specific" personal data. The implementing regulation now exists: **PP 33/2026, promulgated 16 July 2026, in force 16 January 2027**, about three weeks after this research. It makes an impact assessment mandatory for specific data, before processing starts. A child age band without name or birth date is a lower-risk choice, but it is not clearly outside the children's-data rules.

### Cited Findings

**Source note.** Article references are from a copy of the full PP text hosted at pemerintahdigital.id, read directly. It is not the official JDIH file, contains scanning errors, and should be checked against the State Gazette (LN 2026 No. 88, TLN 7190).

**Classification**
- [A] UU 27/2022 Art. 4 lists as specific data: health, biometric, genetic, criminal record, child and personal financial data, plus others set by law — [UU 27/2022](https://id.wikisource.org/wiki/Undang-Undang_Republik_Indonesia_Nomor_27_Tahun_2022)
- [A] PP Art. 6(1)(e)–(f) repeats both. The elucidation defines "data Anak" simply as a child's personal data, and personal financial data as "including but not limited to" bank deposits, savings, time deposits and credit card data — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [A] Marital status, full name, sex and religion are *general* personal data (Art. 7(1)) — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [A] A child is anyone under 18 **and not yet married** (Art. 1(21)) — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)

**Legal basis, consent and information**
- [A] Six legal bases exist, including explicit consent, contract performance and legitimate interest (Art. 30(3)); consent is not the only route — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [A] Consent must be free, informed, specific and unambiguous (Art. 32). The elucidation gives bundling consent with terms and conditions as an example of ambiguity. Proof of consent must be available (Art. 36) — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [A] Refusing consent must not reduce the service unless the service needs that data (Art. 35(1)); consent must not be sought by deceptive means (Art. 35(3)) — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [A] Before processing, under any legal basis, users must be told legality, purpose, data types and relevance, retention, details collected, duration and rights (Art. 62) — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [A] After a verified withdrawal of consent, processing stops within 3 × 24 hours (Art. 92) — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)

**Minimisation, retention, impact assessment, officer**
- [A] Data must be limited to what the purpose requires (Arts. 58–59), by default (Art. 124(2)(b)); a written retention policy is required — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [A] Impact assessment is mandatory for high-risk processing, which expressly includes processing specific data, large-scale processing, systematic evaluation or scoring, and new technology; the elucidation names artificial intelligence (Art. 120) — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [A] It must be done **before** processing and cover description and purpose, necessity and proportionality, risks, and safeguards; it is documented and reviewed when risk changes (Art. 121) — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [A] A data protection officer is required where, among other cases, core activity is large-scale processing of specific data — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf). [C] "Large scale" is judged in context with no fixed number — [SIP Law Firm](https://siplawfirm.id/resources/pp-33-2026-pelindungan-data-pribadi)
- [A] Sending data abroad requires equal or higher protection there, otherwise binding safeguards, otherwise consent (Art. 165) — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [A] Administrative fine of up to 2% of annual revenue (Art. 185) — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)

**Children**
- [A] UU Art. 25: child data needs special handling and consent of a parent and/or guardian — [UU 27/2022](https://id.wikisource.org/wiki/Undang-Undang_Republik_Indonesia_Nomor_27_Tahun_2022)
- [A] PP Art. 38: take steps to identify children in line with the purpose, obtain parent or guardian consent, **verify** that consent using available technology, and have a procedure for when the child turns adult — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [C] Press reading: a simple consent button or self-declaration of parental permission is not enough — [Katadata, 3 Sep 2026](https://katadata.co.id/finansial/makro/6a9979b7c5745/pp-pelindungan-data-pribadi-berlaku-januari-2027-ini-aturan-baru-data-anak)
- [C] Separate child-online-safety rules (PP Tunas) have applied since 28 March 2026, with Permenkomdigi 9/2026 as technical guidance; they cover services designed for or likely to be accessed by children and restrict profiling of children (snippets) — [Bisnis.com](https://teknologi.bisnis.com/read/20260505/101/1971394/10-kewajiban-platform-dalam-pp-tunas-yang-perlu-diketahui-pse), [Kontan](https://industri.kontan.co.id/news/pp-tunas-berlaku-platform-digital-wajib-verifikasi-usia-dan-batasi-profiling-anak)

**Status in December 2026**
- [A] In force six months after promulgation, i.e. 16 January 2027 (Art. 225). Until agency rules are issued, processing continues so long as it does not conflict with the PP (Art. 223) — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)
- [C] The presidential regulation creating the supervisory agency was submitted to the President, per Komdigi on 4 November 2026; Komdigi performs the function meanwhile — [Katadata, 5 Nov 2026](https://katadata.co.id/digital/teknologi/6aec368e80c97/komdigi-perpres-lembaga-pengawas-pdp-masuk-tahap-final). I found no report that it had been signed.
- [A] Detailed rules on impact assessments (Art. 122(2)), automated processing (Art. 96) and officers (Art. 142(2)) are left to that agency — [PP 33/2026](https://pemerintahdigital.id/assets/resources/PP33_2026-PeraturanPelaksanaanUU27_2022_PerlindunganDataPribadi.pdf)

### Inferences (not legal advice; confirm with Indonesian counsel)
- **An impact assessment is needed.** Income, debts and balances very likely count as personal financial data given the open-ended definition, and Art. 120(2)(b) has no size threshold as written. It should be complete before the onboarding feature processes real data. Using AI for wording or suggestions adds a second trigger.
- **Age band only is the better design.** It meets the minimisation test (cost depends on stage, not name or birth date) and limits harm if leaked. However, a band stored in an identifiable parent's account is arguably still information about a child who can be identified through that parent. I found no official guidance settling this. Treat it as child data in the assessment.
- Lower risk further: store a **count per band** (0–5, 6–12, 13–17) with no per-child record, name, school, sex or photo; make it optional; allow deletion. The band is entered by the parent about household costs, so the parent is the one consenting, but how much verification Art. 38(4) requires here is unclear. A plain "Saya orang tua/wali" confirmation may not satisfy it.
- Even less data: ask which child costs exist (popok/susu, SPP, uang jajan) and skip ages. This gives the plan most of what it needs.
- Keep plan-calculation consent separate from marketing and from AI processing. Do not bundle with terms. A user who declines optional questions still gets a plan.
- Set a minimum age for account holders (18+) and a way to handle under-18s; otherwise the verified-parental-consent and child-online rules may apply directly.
- If an AI provider or hosting is outside Indonesia, the transfer rules apply. Send no child bands or raw financial data where a calculated, de-identified summary is enough.

### Gaps
- Official guidance on whether parent-supplied age bands are "data Anak", and on acceptable verification.
- Whether the agency regulation was signed in late November or December 2026.
- Whether OJK rules apply to a budgeting app that gives a plan; not researched here.

## 6. Design implications for a one-month plan (synthesis; all inference)

### Takeaway
Ask few facts, show an honest and editable plan quickly, include a reserve, and let the first period correct the estimates.

### Cited Findings
- No new sources; this section draws on the findings cited in sections 1–5.

### Inferences

| Step | Ask | Why it is needed | If skipped |
|---|---|---|---|
| 1 | Main aim this month | Sets the order of priorities | "Cukup sampai gajian" |
| 2 | Who depends on this money; child count per age band (optional) | Shapes categories | One adult, plan marked less certain |
| 3 | How income arrives and next payday | Sets the period | Calendar month |
| 4 | Income amount; if irregular, lowest recent month | Sets the ceiling | Plan uses money on hand |
| 5 | Money available now | Allows a start today | Plan starts next payday |
| 6 | Bills and debt payments still due before payday | Protected first | Warning that bills are missing |
| 7 | What is different this month | Corrects underestimates | Larger visible reserve |

- **Present the plan** in this order: amount until payday; bills already set aside; weekly flexible amount; reserve; goal. Label each line "dari jawabanmu" or "perkiraan", with the reason and an edit control. Ask for confirmation before saving.
- **Mid-period start:** cover today to the next payday from money on hand, excluding bills already paid; build the first full plan at that payday.
- **Irregular income:** lowest recent month as the base; allocate extra money when it arrives, not before.
- **Make it stick:** weekly check-in, move money without blame, carry leftovers forward, one-tap restart from today, month-two plan from real entries.
- **Measure:** completion per step, skips per question, share of plan lines edited, first entry within 48 hours, still active at the second payday, and planned vs actual by category. Test the explanation line and the reserve size, since neither has strong evidence in this setting.

### Gaps
- None of these steps has been tested with Indonesian users as a sequence. Usability testing should include a single parent, an irregular earner, a couple with separate money, and someone whose essentials exceed income.
