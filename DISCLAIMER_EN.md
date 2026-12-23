# Disclaimer and Terms of Use

**Version v1.0 · Effective 2026-12-09 · Applies to: all code, documentation and subscription files (`api/*.json`, `api/*.txt`) in this repository**

[中文](DISCLAIMER.md) · [README](README.md)

> **Bottom line:** this project is a **config text generator**. It is not a content provider, not a streaming platform, and not a proxy or CDN. It only arranges the **addresses and category labels** of third-party video endpoints into text. It does not store, cache or proxy any audiovisual content. You bear all usage and compliance risk yourself. **This disclaimer cannot waive liability imposed by mandatory law**, and it cannot turn an unlawful act into a lawful one.

---

## 1. Acceptance and scope

1.1 By accessing this repository, cloning or forking the code, importing any subscription file, or deploying this project, you confirm that you have **read and accepted** this disclaimer and these terms in full.

1.2 If you disagree with any part, stop using the project immediately and delete all copies and generated subscription files in your possession.

1.3 This disclaimer governs the relationship between the maintainer ("we") and any user ("you"). It does not affect claims by third-party rights holders or regulators.

---

## 2. Definitions

2.1 **The Software**: the source code, workflows and documentation in this repository.

2.2 **Subscription files**: the generated configuration text (TVBox / YSC single-repo and multi-repo, MoonTV family, generic JSON array, plain-text list, health report, etc.).

2.3 **Video endpoints**: third-party Apple CMS style JSON endpoints (`.../api.php/provide/vod` and similar).

2.4 **Third-party content**: all audiovisual works, images, text, advertising, links and metadata served by the sites behind those endpoints.

2.5 **User**: anyone who accesses, deploys, imports or otherwise uses the Software or the subscription files.

---

## 3. Nature of the project and limits of its behaviour

3.1 The Software does exactly three things: (a) collects endpoint addresses you entered yourself or that come from third-party lists you configured; (b) sends a request to each endpoint to check whether it responds and counts the returned items; (c) writes JSON / TXT files.

3.2 The Software does **none** of the following: it does not crawl, download, store, cache, transcode, proxy, accelerate or mirror any audiovisual content; it does not crack or circumvent any technological protection measure (DRM, encryption, signatures, authentication, geo-blocking); it does not store titles, posters, episodes, playback URLs, viewing history or any personally identifiable information; it does not provide playback capability.

3.3 The output **is only a list of addresses with category labels**. It contains no audiovisual content itself.

3.4 This project is not a content platform, app store, CDN, proxy service, payment or advertising entity, and it does not recommend, endorse or co-operate any endpoint.

---

## 4. Third-party content and intellectual property

4.1 Copyright, trademark, portrait and other rights in third-party content **belong to their respective owners**. This project holds no licence for any film, music, animation, sports, variety or other work, and grants you none.

4.2 Endpoints are entered by you, or come from third-party lists you configured. We do not review, endorse or verify their rights status or legality.

4.3 We make **no warranty** that any endpoint is licensed, or that its content does not infringe copyright, the right of dissemination over information networks, trademark or other rights.

4.4 Any dispute, investigation or claim arising from your use of an endpoint **is yours alone**.

---

## 5. No warranty

5.1 The Software and all subscription files are provided **"AS IS"** and **"AS AVAILABLE"**.

5.2 To the maximum extent permitted by law, we **disclaim** all express or implied warranties, including merchantability, fitness for a particular purpose, non-infringement, accuracy, completeness, timeliness, uninterrupted or error-free operation, freedom from viruses or malicious code, and absence of advertising or unlawful or objectionable material.

5.3 We do not warrant that any endpoint is reachable, playable, of acceptable quality, contains the titles you want, is up to date, available in your region, or will still exist tomorrow.

5.4 Third-party endpoints may fail, change, be hijacked, be poisoned or turn malicious at any time. **You must assess and bear all resulting risk**, including risks to your devices, accounts, data and network security.

---

## 6. Your obligations

You represent and warrant that you will:

- **(a) Check legality yourself** — confirm compliance with the laws, regulations, ISP terms and platform rules that apply to you before use.
- **(b) Limit the purpose** — use the project only for personal study, technical research and private use; never for commercial purposes or profit-making distribution.
- **(c) Not provide a public service** — not use the subscription files or derived configs to run any public-facing website, app, IPTV service, set-top-box firmware, paid group or any on-demand / live service for others.
- **(d) Not circumvent or crack** — not bypass technological protection measures, break encryption, scrape at scale or burden third-party sites.
- **(e) Not alter rights information** — not remove, alter or forge rights management information, watermarks or attribution.
- **(f) Comply with content law** — not use this project to create, copy, publish or disseminate information prohibited by law.
- **(g) Protect minors** — not provide this project, its subscription files or restricted entries to minors; guardians are responsible for those in their care.
- **(h) Secure your devices** — endpoints of unknown origin may carry malicious scripts, phishing pages or ads; take your own precautions.

---

## 7. Restricted content and age limits (important)

7.1 The source list in this repository **may include** third-party endpoints labelled "adult / NSFW", and that label may be carried into the generated files.

7.2 Such entries are **for users who have reached the age of majority where they live (usually 18)**. Anyone below that age must not access, import or use them.

7.3 Where such content is prohibited in your jurisdiction, **you must filter it out and must not access it**. Providing an address list is not a licence or an invitation to view that content.

7.4 We do not produce, review or store such content; we only label third-party addresses. We may remove or block such entries at any time without notice.

7.5 **Legal notice:** in jurisdictions including mainland China, producing, copying, publishing, selling or disseminating obscene material — and providing links, pointers or assistance to obscene electronic information — may constitute a criminal offence and attract administrative penalties. **You must judge this for yourself and bear all consequences.**

7.6 **Isolation policy:** the generator separates entries labelled "18+" and "adult / 🔞" into two independent buckets, published only under `api/18plus/` and `api/adult/` respectively (each with its own `lite/` variant). Restricted entries are **never** included in the general configuration (`api/tvbox.json`, `api/moontv.json`, `api/libretv.json`, `api/list.json`, category configs, `api/sources.txt`, `api/healthy.json`), and their subscription links are not listed on the README or the public dashboard. No restricted bucket may be merged into another. The maintainer may change classification rules or remove restricted buckets at any time without notice.

---

## 8. Limitation of liability

8.1 To the maximum extent permitted by law, the maintainer and contributors are **not liable** for any indirect, incidental, special, punitive or consequential damages, including lost profits, lost goodwill, lost data, damaged devices, interrupted subscriptions, third-party claims, administrative penalties and litigation costs.

8.2 This limitation applies to every theory of liability — contract, tort (including negligence), strict liability or otherwise.

8.3 **Aggregate cap:** our total liability to you shall not exceed the amount you actually paid for this project. The project is free, so that cap is **zero**.

8.4 Nothing in this section excludes liability that mandatory law does not permit to be excluded (for example, damage caused intentionally or by gross negligence, or liability for personal injury).

---

## 9. Your indemnity

9.1 You will **indemnify and hold harmless** the maintainer against any claim, action, administrative penalty, loss and reasonable cost (including legal fees) arising from your use of the project, your breach of this disclaimer, or your infringement of third-party rights.

9.2 Note: in consumer contracts or standard-form terms, the effect of this clause may be limited by mandatory law where you live; that limitation does not affect its application elsewhere.

---

## 10. Infringement notices and takedown

10.1 **Channel:** a rights holder who believes the address lists, documentation or other material here infringe their rights may submit a notice through this repository's **Issues**.

10.2 **A valid notice should include**: (i) the claimant's identity and proof of rights; (ii) the precise location of the material (file path, source `id` or endpoint address); (iii) a specific request (remove / block / disable); (iv) valid contact details; (v) a statement that the notice is accurate and that the claimant accepts liability for it.

10.3 **Handling:** on receipt of a compliant notice we will verify it within a reasonable period and take necessary measures such as removal, blocking or disabling. Repeatedly infringing entries may be removed permanently, and removals are retained (the `removed` field in `sources.json`).

10.4 **Counter-notice:** a party whose entry was removed may submit a counter-notice; we will forward it to the claimant and proceed accordingly.

10.5 **Abusive notices:** anyone who submits a false, malicious or abusive notice bears liability for the resulting loss.

10.6 **Proper target:** the sites and their operators actually provide the content. Rights holders should address them first. Providing an address list does not make this project liable for those sites' infringement.

---

## 11. Scope of licence

11.1 Original code and documentation in this repository are licensed under the **MIT License**; see `LICENSE`.

11.2 MIT **covers only** original code and documentation here. It does **not** cover any third-party content, endpoint, trademark, logo, data or asset.

11.3 You may not use the project's name or marks to suggest endorsement, partnership or affiliation with the maintainer.

11.4 If this repository is archived, made private or deleted, continued use and distribution of forks or copies is the responsibility of whoever holds them.

---

## 12. Platform rules and availability

12.1 This repository is hosted on GitHub, so you must also comply with GitHub's Terms of Service and Acceptable Use Policies, which restrict, among other things, sexually explicit or obscene material and infringing content.

12.2 The hosting platform may remove content, restrict repository visibility or suspend accounts. We make no guarantee and accept no liability in that respect.

12.3 We may stop maintaining the project, archive it, clear the source list or delete the repository at any time without prior notice.

---

## 13. Governing law and disputes

13.1 This disclaimer is governed by the **laws of the People's Republic of China**, excluding conflict-of-law rules.

13.2 Disputes arising from this disclaimer or the project shall first be addressed through good-faith negotiation; failing that, they shall be submitted to a competent court.

13.3 If mandatory consumer-protection law where you live grants you stronger rights, those mandatory provisions prevail.

---

## 14. Severability and no waiver

14.1 If any provision is held invalid or unenforceable, the remaining provisions stay in force, and the affected provision shall be adjusted to the minimum extent needed to give effect to its intent.

14.2 Our failure to exercise any right under this disclaimer is **not a waiver** of that right.

---

## 15. Changes and effective date

15.1 We may revise this disclaimer at any time; revisions are recorded in this repository's commit history.

15.2 Continued use after a revision is published constitutes acceptance of the revised version.

15.3 Current version: **v1.0, effective 2026-12-09**.

---

## 16. Contact

- Infringement notices and technical questions: this repository's **Issues**
- Security issues: contact us privately through Issues (do not disclose exploitable details publicly)

---

## 17. Final statement

17.1 This disclaimer **is not legal advice** and does not replace advice from a qualified lawyer.

17.2 It **cannot waive** liability that mandatory law imposes on the maintainer or on you, and it **cannot waive** your own compliance obligations.

17.3 **"We disclaim everything" is not a defence to infringement.** For infringing or unlawful content, actual or constructive knowledge is enough to create liability, and a disclaimer does not change that.

17.4 If you are unsure whether this project is lawful where you live, **stop using it** and consult a local lawyer.

---

*By using this project you confirm that you have read, understood and accepted all of the terms above.*
