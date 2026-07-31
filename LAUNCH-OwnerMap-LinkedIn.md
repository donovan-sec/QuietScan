# OwnerMap — LinkedIn post (recruiter / hiring-manager facing)

> Goal: not downloads. Signal. Make a hiring manager think "I want to talk to this person."
> Angle: builder who ships. The tool is the proof, you're the product.
> Rules baked in: no em dashes, contractions on, short lines (line breaks are the formatting on LinkedIn), security shown not stated, soft CTA.

---

## MAIN POST

Most people complain about audit prep.

I built something instead.

Every SOX, ISO 27001, and NIST audit I've been part of surfaces the same gap:
nobody can prove who owns each Entra ID group.

Group ownership is the forgotten first step of every access-request process.
Helpdesk can't identify an approver. Auditors flag it. Everyone scrambles.

So I shipped OwnerMap.

It's a single HTML file. No install, no agent, nothing to deploy.
You open it, sign in, and it:

- enumerates every group in the tenant
- flags the ones with no owner as HIGH risk
- shows your owner-coverage percentage at a glance
- exports the whole thing to CSV for ticketing or the auditor

It runs entirely in your browser against Microsoft Graph.
Tokens live in memory and never get stored. Nothing leaves your tenant.

Free. Open source. MIT licensed.

If you run M365 or you've ever sat through an access review,
I'd genuinely like to hear where it holds up and where it doesn't.

Link in the comments.

#Microsoft365 #EntraID #IdentityGovernance #CyberSecurity #IAM

---

## CTA (first comment — put the link here, not in the post body)

GitHub: https://github.com/donovan-sec/OwnerMap

Built it solo. Happy to walk through how it works or why ownerless groups
quietly fail audits if that's useful to anyone.

---

## SHORTER VARIANT (if the main feels long)

Every audit, the same gap: nobody can prove who owns each Entra ID group.

So I built OwnerMap.

Single HTML file. No install. Open it, sign in, and it flags every group
with no owner as HIGH risk, shows your owner-coverage %, and exports to CSV
for the auditor.

Runs in your browser against Microsoft Graph. Tokens stay in memory.
Nothing leaves your tenant.

Free and open source. Link in the comments.

If you run M365, tell me where it breaks.

#EntraID #Microsoft365 #IAM #CyberSecurity

---

## TACTICAL NOTES

1. **Link goes in the FIRST COMMENT, not the post.** LinkedIn suppresses reach
   on posts with external links in the body. Post the text, then immediately
   comment the GitHub link. This is the single biggest reach lever.

2. **Name coherence check before you post.** Your LinkedIn name, your GitHub
   (donovan-sec), and the repo's LICENSE (Donovan Farrell) all need to obviously
   be the same person. A recruiter WILL click through. If the trail is muddy you
   lose the credibility the post just built. 30-second check.

3. **First 2 lines are everything.** LinkedIn truncates at "...see more". The
   hook ("Most people complain about audit prep. I built something instead.")
   has to earn the click-to-expand on its own.

4. **Reply to every comment in the first 2 hours.** Early engagement velocity
   drives the algorithm. Even a "thanks, appreciate it" counts. This is where a
   recruiter's comment turns into a DM.

5. **Pin a screenshot.** A clean shot of the dashboard (the HIGH-risk flags +
   coverage %) as the post image massively outperforms text-only. You already
   have docs/ownermap-screenshot.png in the repo.

6. **Best post time for this audience:** Tuesday-Thursday, 8-10am Central.
   IT/security decision-makers check LinkedIn over morning coffee.

7. **Don't say "looking for work."** The post says it for you. If a recruiter
   bites, THEY raise it. Desperation kills the builder-who-ships signal.
