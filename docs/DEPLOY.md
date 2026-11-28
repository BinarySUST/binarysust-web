# Deploying Binary SUST ($0, no credit card)

Set this up once with a **club-owned Google account** (for example binary.sust@gmail.com), not a
personal one, so the next committee inherits it. Use the same account for every service below.

| Piece                      | Service                                                           | Free tier used                      |
| -------------------------- | ----------------------------------------------------------------- | ----------------------------------- |
| Public site + `/api` proxy | Cloudflare Pages                                                  | static hosting, unlimited bandwidth |
| Go API                     | Oracle Cloud VPS + Cloudflare Tunnel                              | Always Free ARM VM; tunnel is free  |
| Database                   | Supabase                                                          | 500 MB Postgres                     |
| Media                      | GitHub repo `BinarySUST/binarysust-media` + its own Pages project |                                     |
| Builds                     | GitHub Actions                                                    | unlimited on public repos           |
| Sign-in                    | Google OAuth                                                      | no billing account needed           |
| Mail (optional)            | Resend, from `mail.binarysust.org`                                | about 100 emails/day                |

## 0. Terraform (Cloudflare, Supabase, GitHub secrets)

`infra/terraform/` creates the cloud side: the Supabase project, the Cloudflare Tunnel and its `api.` DNS record,
both Pages projects with their custom domains and DNS, the apex → www redirect, and a Pages-only deploy token that
it writes to the repository's `CLOUDFLARE_API_TOKEN` / `CLOUDFLARE_ACCOUNT_ID` secrets. It does not touch the VPS
or deploy code. Actions → **terraform** plans on every pull request that changes it, and applies only when run by
hand from `main` with **apply** ticked.

Do this once, after the domain is on Cloudflare (step 4, "Domain") and before steps 1, 3 and 4:

1. **HCP Terraform** (app.terraform.io, free, no card): create an organization, then a workspace named
   `binarysust-prod` of type **CLI-driven**, and set its Settings → Execution Mode to **Local** (HCP only stores
   state; state holds secrets, so keep the organization to the committee). Create a team or user API token.
2. **Tokens** (all from the club accounts):
   - Cloudflare → My Profile → API Tokens → custom token with Account: _Cloudflare Tunnel: Edit_,
     _Cloudflare Pages: Edit_, _Account Settings: Read_; Zone (binarysust.org): _DNS: Edit_,
     _Single Redirect: Edit_, _Zone: Read_; User: _API Tokens: Edit_ (to create the deploy token).
   - Supabase → Account → Access Tokens → new token.
   - GitHub → fine-grained PAT on `BinarySUST/binarysust-web`: **Secrets: read and write**.
3. In `BinarySUST/binarysust-web` → Settings → Secrets and variables → Actions:
   - Secrets: `TF_API_TOKEN`, `TF_CLOUDFLARE_API_TOKEN`, `SUPABASE_ACCESS_TOKEN`, `TF_GITHUB_TOKEN`
   - Variables: `TF_CLOUD_ORGANIZATION`, `CLOUDFLARE_ACCOUNT_ID`, `SUPABASE_ORGANIZATION_ID` (the org slug)
4. Actions → **terraform** → Run workflow on `main`, **apply** ticked. Check the plan in the run summary first
   by running it once without **apply**.

**Already created by hand?** Import before the first apply instead of letting Terraform create duplicates
(from `infra/terraform`, with the same env vars as the workflow):
`terraform import supabase_project.main <project-ref>`,
`terraform import cloudflare_pages_project.site <account-id>/binarysust`,
`terraform import 'cloudflare_pages_domain.this["apex"]' <account-id>/binarysust/binarysust.org`,
`terraform import 'cloudflare_dns_record.pages["apex"]' <zone-id>/<record-id>`, and so on for `www`, `media`
and the redirect ruleset (`cloudflare_ruleset.redirects`, `zones/<zone-id>/<ruleset-id>`). A tunnel made in the dashboard is imported too:
`terraform import cloudflare_zero_trust_tunnel_cloudflared.api <account-id>/<tunnel-id>`,
`terraform import cloudflare_zero_trust_tunnel_cloudflared_config.api <account-id>/<tunnel-id>` and
`terraform import cloudflare_dns_record.api <zone-id>/<record-id>`; the connector on the VPS keeps running.

Read secrets back from state with `terraform output -raw <name>`: `tunnel_token`, `database_password`,
`supabase_pooler`.

## 1. Supabase (database only)

Supabase is used only as Postgres: no Supabase Auth, Storage or Data API. Sign-in, uploads and the API are ours.
Terraform (step 0) creates project `binarysust` in Singapore (`ap-southeast-1`) with a generated password
(`terraform output -raw database_password`). Then, once:

1. **Turn off the Data API** (Project Settings → Data API → disable). Left on, Supabase serves tables in
   `public` over REST and GraphQL to anyone holding the project's anon key.
2. In the SQL editor, take away what Supabase grants its Data API roles:
   ```sql
   -- Supabase-only roles get nothing in the API's schema, now or for tables created later.
   REVOKE ALL ON ALL TABLES IN SCHEMA public FROM anon, authenticated;
   REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM anon, authenticated;
   REVOKE ALL ON ALL FUNCTIONS IN SCHEMA public FROM anon, authenticated;
   ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public REVOKE ALL ON TABLES FROM anon, authenticated;
   ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public REVOKE ALL ON SEQUENCES FROM anon, authenticated;
   ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public REVOKE ALL ON FUNCTIONS FROM anon, authenticated;
   ```
3. Connect → **Session pooler** connection string (IPv4, supports prepared statements; the direct connection is
   IPv6-only on the free plan). With the `postgres` password it is `DATABASE_URL` for the VPS (step 3). The API
   is the only database client: CI builds the site from the snapshot the API stores in Workers KV (step 5).
4. Projects set up before the API published snapshots had a read-only `site_reader` role for CI. Drop it:
   `REASSIGN OWNED BY site_reader TO postgres; DROP OWNED BY site_reader; DROP ROLE site_reader;`

## 2. Google sign-in

Done 2026-11-20 as binary.sust@gmail.com: project `binarysust`, OAuth client **binarysust-web prod**. To redo it:

1. console.cloud.google.com → new project `binarysust`, no organization (do **not** enable billing).
2. Google Auth Platform → Get started: app name "Binary SUST", support and contact email binary.sust@gmail.com,
   audience **External**. No logo: a logo forces Google's brand verification.
3. Branding: home page `https://www.binarysust.org`, privacy policy `https://www.binarysust.org/privacy`,
   authorized domain `binarysust.org`. Then Audience → **Publish app**. The scopes are only `openid email profile`,
   so no verification is needed; while the app is in Testing only listed test users can sign in.
4. Clients → Create client → Web application. One authorized redirect URI, nothing else:
   `https://www.binarysust.org/api/v1/auth/google/callback`. Local dev signs in with `DEV_ADMIN_EMAIL` instead.
5. Copy the client ID and secret into `/etc/binarysust-api.env` (step 3). Google shows the secret only once; if it
   is lost, add a new secret to the client and delete the old one.

The API builds the callback from `PUBLIC_URL`, so set `PUBLIC_URL=https://www.binarysust.org` on the VPS too.
Also set `CORS_ORIGINS=https://www.binarysust.org`: the `/api` proxy forwards the site's `Origin`, and without it
every save in the dashboard fails with "Cross-origin request rejected".

## 3. VPS (Go API)

The API runs as a static linux/arm64 binary under systemd on the club's Oracle Cloud VM (Ubuntu 22.04,
aarch64). OpenLiteSpeed already owns ports 80/443 there, so the API listens on port 8081
(closed to the internet by ufw) and Cloudflare Tunnel publishes it as `api.binarysust.org`. Nobody visits that
hostname directly: the site's `/api/*` Pages Function proxies to it, so members only ever see `binarysust.org/api`.

1. **One-time setup** from the repository root (needs an SSH user with sudo):
   ```sh
   scp -r infra/vps <user>@<host>:/tmp/binarysust-vps
   ssh <user>@<host> bash /tmp/binarysust-vps/setup.sh
   ```
   It creates `/opt/binarysust-api/`, installs and enables `binarysust-api.service`, and creates
   `/etc/binarysust-api.env` (root, 0600) from `infra/vps/binarysust-api.env.example`. Re-running it is safe.
2. Fill in the env file on the VPS (`sudo nano /etc/binarysust-api.env`). Only `DATABASE_URL` is required, and
   the API boots with it alone:
   - `DATABASE_URL`: Supabase session pooler string (user `postgres.<project-ref>`, with the password)
   - Optional, each turns on a feature: `PUBLIC_URL`, `EKMAN_SECRET` (`openssl rand -base64 48`),
     `GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET` (Google sign-in), the `GITHUB_MEDIA_*` trio (uploads),
     `GITHUB_REPOSITORY`/`GITHUB_DISPATCH_TOKEN` (auto-republish, step 5), the `SNAPSHOT_KV_*` pair with
     `CLOUDFLARE_ACCOUNT_ID` (the snapshot the site is built from, step 5), and `RESEND_API_KEY` with
     `MAIL_FROM=noreply@mail.binarysust.org` and `MAIL_REPLY_TO=binary.sust@gmail.com` (mail). Uncomment them
     as you get the values, then `sudo systemctl restart binarysust-api`.

   Mail goes through Resend (`apps/api/docs/adr/0001-mail-through-resend.md`). The sending domain
   `mail.binarysust.org` is verified in Resend (its DNS records are on Cloudflare), so `MAIL_FROM` must be on it. Create
   a **Sending access** API key for that domain in Resend → API keys. The free plan sends about 100 emails a day.

3. **Cloudflare Tunnel**: Terraform (step 0) creates tunnel `binarysust-vps`, routes `api.binarysust.org` to
   `localhost:8081` and adds the DNS record. Install the connector on the VPS once, with the token from
   `terraform output -raw tunnel_token`:
   ```sh
   curl -fsSL https://pkg.cloudflare.com/cloudflare-main.gpg | sudo tee /usr/share/keyrings/cloudflare-main.gpg >/dev/null
   echo 'deb [signed-by=/usr/share/keyrings/cloudflare-main.gpg] https://pkg.cloudflare.com/cloudflared any main' \
     | sudo tee /etc/apt/sources.list.d/cloudflared.list
   sudo apt-get update && sudo apt-get install -y cloudflared
   sudo cloudflared service install <token>
   ```
   The tunnel shows as Healthy in Zero Trust → Networks → Tunnels.
4. GitHub secrets for `deploy-api` (step 5), then Actions → **deploy-api** → Run workflow. It runs the Go tests,
   builds, uploads to `/opt/binarysust-api/releases/<sha>/`, switches `current`, restarts the service (migrations
   run on boot) and checks `/healthz`, rolling back to the previous release if it fails. After that, every push
   to `main` that touches `apps/api/**` deploys. Check `https://api.binarysust.org/healthz`.

Useful on the VPS: `sudo systemctl status binarysust-api`, `sudo journalctl -u binarysust-api -f`.

## 4. Cloudflare Pages (site)

Terraform (step 0) creates the `binarysust` and `binarysust-media` Pages projects, their custom domains
(`binarysust.org`, `www.binarysust.org`, `media.binarysust.org`) with DNS records, the apex → www 301 redirect,
and the deploy token in GitHub secrets. `API_ORIGIN` (`https://api.binarysust.org`) lives in
`apps/web/wrangler.toml`, which every deploy uploads. Only the domain itself is set up by hand:

### Domain: binarysust.org

The club owns `binarysust.org` at Namecheap (expires 2027-09-20). Cloudflare's free plan hosts its DNS, and no card is needed.

1. Cloudflare dashboard → **Add a domain** → `binarysust.org` → Free plan. Cloudflare shows two nameservers.
2. Namecheap → Domain List → `binarysust.org` → Nameservers → **Custom DNS**, then paste both Cloudflare nameservers. It usually takes effect within an hour, and at most 24 hours.
3. Keep `binary.sust@gmail.com` as the Namecheap contact, and turn on auto-renew. If the domain lapses, the site, sign-in and media all go down.

## 5. GitHub

In `BinarySUST/binarysust-web` → Settings → Secrets and variables → Actions:

- `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID`: written by Terraform (step 0)
- `SNAPSHOT_KV_NAMESPACE_ID`, `SNAPSHOT_KV_READ_TOKEN`: see "Snapshot store" below
- Delete `SNAPSHOT_DATABASE_URL` if it is still there: CI no longer reads the database.
- `VPS_HOST`, `VPS_USER`: the VM's address and an SSH user with passwordless sudo
- `VPS_SSH_KEY`: that user's private key
- `VPS_KNOWN_HOSTS`: output of `ssh-keyscan -t ed25519 <host>`, so the workflow pins the host key

Tokens the API uses (paste them into `/etc/binarysust-api.env` on the VPS): create **fine-grained personal access tokens** from the club's
GitHub account, owned by the `BinarySUST` org:

- `GITHUB_DISPATCH_TOKEN`: repository `binarysust-web`, permission **Contents: read and write** (needed for `repository_dispatch`).
- `GITHUB_MEDIA_TOKEN`: repository `binarysust-media`, permission **Contents: read and write**.

Set their expiry to one year and add renewing them to the committee handover checklist. A GitHub App is
the long-term replacement (see ARCHITECTURE.md, open questions).

### Snapshot store (Workers KV)

The API builds the snapshot and stores it in Workers KV, and the publish workflow reads it from there
(docs/adr/0002-snapshot-in-workers-kv.md). Workers KV is on Cloudflare's free plan with no card; R2 would need one.

1. Cloudflare dashboard → Storage & Databases → **Workers KV** → Create namespace `binarysust-snapshot`. Copy its ID.
2. My Profile → API Tokens → two custom tokens, each with Account: _Workers KV Storage_ only:
   - **Edit**, for the API: `SNAPSHOT_KV_TOKEN` in `/etc/binarysust-api.env`, next to `SNAPSHOT_KV_NAMESPACE_ID`
     and `CLOUDFLARE_ACCOUNT_ID`.
   - **Read**, for CI: the `SNAPSHOT_KV_READ_TOKEN` secret, next to the `SNAPSHOT_KV_NAMESPACE_ID` secret.
3. `sudo systemctl restart binarysust-api`. At boot the API stores the current snapshot and dispatches a build;
   its log says `republish: published snapshot`.

Each changed publish writes two keys: `snapshot:<hash>` (expires after 30 days) and `latest`. That stays far below
the free plan's 1,000 writes a day. The API also republishes at 00:05 Asia/Dhaka when the date changes what the
site shows, and an admin can force a rebuild with `POST /api/v1/site/republish`.

`binarysust-media` deploys itself to the `binarysust-media` Pages project on every push. It needs the same two Cloudflare secrets: add `binarysust-media` to `github_repositories` in
`infra/terraform/variables.tf` once that repository exists.

## 6. First publish

Actions → **publish** → Run workflow. Sign-up is invite-only (only emails on a person can sign in), so
make yourself the first admin from the Supabase SQL editor before signing in. Roles belong to a
_person_ (a public profile), so create yours and grant it a permanent admin role:

```sql
INSERT INTO persons (handle, name, email) VALUES ('your-handle', 'Your Name', 'you@gmail.com');
INSERT INTO role_grants (person_id, role, term_id)
SELECT id, 'admin', NULL FROM persons WHERE email = 'you@gmail.com';
```

Emails must be lowercase. Then open `https://www.binarysust.org/login` and sign in with Google.
To let anyone else sign in, add their email to their person in the dashboard's **People** section.

After that, give out every other role from the dashboard's **Committee & roles** section.

## Yearly handover checklist

- Dashboard → Committee & roles → create the new term, fill its seats, click **Make current**.
- Rotate `GITHUB_*`, `TF_*` and the two `SNAPSHOT_KV` tokens if they expire within 3 months.
- Hand over the HCP Terraform organization (it holds the state) along with the other club accounts.
- Check the `binarysust.org` renewal date at Namecheap (next: 2027-09-20).
- Make sure at least two people know the club Google account's password and have recovery set up. The account
  also owns the `binarysust` Google Cloud project (Google sign-in).
