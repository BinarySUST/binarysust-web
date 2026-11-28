# ADR 0001: Mail goes through Resend, not Brevo

- Status: accepted
- Date: 2026-11-29

The architecture review rejected Resend because it needs a verified domain, and no one could verify one then. The club now owns `binarysust.org` on Cloudflare, and Resend has verified `mail.binarysust.org`. So all API mail (membership approval and rejection, RSVP confirmation, waitlist promotion) now goes through Resend, and Brevo is removed. Mail comes from `Binary SUST <noreply@mail.binarysust.org>`, with Reply-To set to the club's Gmail so replies reach a person. The driver is a small `mail.Sender` in `apps/api/internal/resend`, not part of ekman. With no `RESEND_API_KEY` set, mail is still logged instead of sent.

## Consequences

- **The free plan's daily cap is lower than Brevo's** (about 100 a day, against Brevo's 300). A bulk approval now takes at most 90 applications, so one run plus the day's other mail stays under the cap, and the dashboard disables Approve when more than that are selected.
- **Rate-limited sends are not retried.** A 429, like any other mail failure, is logged and never undoes the decision. Bulk approval sends one mail at a time after each commit, which normally keeps it under the API's per-second limit.
- **The sender must stay on `mail.binarysust.org`.** Mail from the root domain would be refused unless that domain is verified too.
