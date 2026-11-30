# Agent Instructions

## Issues

Before creating an issue, review the available issue templates in the `.github` directory.

When drafting the issue:

- Use the most appropriate template.
- Follow the template structure.
- Fill in all required sections.
- Remove sections that the template explicitly marks as optional or not applicable.
- Do not invent reproduction steps, logs, screenshots, or expected behavior.

## Pull Requests

Before creating a pull request, read `.github/PULL_REQUEST_TEMPLATE.md`.

When drafting the pull request:

- Follow the template structure.
- Use the title format required by the template.
- Fill in or remove each section according to the template guidance.
- Include testing details, or explain why testing was not run.
- Do not invent testing results.
- Do not claim validation, verification, or review steps that were not actually performed.

## Automated Contributions

Fully automated contributions are not considered equivalent to normal community participation.

A contribution may be considered fully automated if it is submitted through an automated agent, or if the submitting account participates in project discussions through an automated agent, without meaningful human review or intervention.

When making this determination, maintainers may consider the overall behavior of the account, including but not limited to disclosed agent usage, interaction patterns, response characteristics, and other available evidence. No single factor is determinative.

Maintainers reserve the right to accept, reject, modify, or reimplement any contribution independently of any action taken against the submitting account. Acceptance of a contribution does not imply acceptance of the submitting account or its contribution method. If an account is determined to be primarily operated through automated processes, we may need to restrict its future participation in contributions until that determination is rescinded.

## Git Commits

When creating commits, follow the repository `git-commit` skill rules:

- Use Conventional Commits title format: `type(scope): subject`.
- Allowed types: `feat`, `fix`, `refactor`, `perf`, `docs`, `style`, `test`, `build`, `ci`, `chore`, `revert`.
- Use a meaningful scope based on the main module, package, or feature.
- Write the subject in imperative mood and describe the actual change.
- Use a concise Markdown list in the commit body, with each item describing one key change.
- Do not invent changes that are not present in the diff.
- Do not describe behavior, refactors, fixes, or tests that are not reflected in the commit.

Include at most one `Co-authored-by` trailer that matches the AI assistant actually used to produce the change.

Examples:

- `Co-authored-by: Codex <267193182+codex@users.noreply.github.com>`
- `Co-authored-by: GitHub Copilot <copilot@github.com>`
- `Co-authored-by: Claude <81847+claude@users.noreply.github.com>`

If you are not one of the listed assistants, do not add a `Co-authored-by` trailer.

Instead, ask the human collaborator to provide the exact `Co-authored-by` trailer to use. Do not invent, infer, or generate one yourself.

## Mod Releases

The `mods` branch (fork `vibecoder11200/OpenList`) is the maintained mod line that runs in
production ("Drive Hub", OpenList container on the AnVPS host, deploy dir `/opt/openlist`).
Frontend patches live in the fork `vibecoder11200/OpenList-Frontend` (branch `mods`) and are
vendored as a build into `public/dist`; `build.sh` uses the committed dist when
`public/dist/index.html` exists instead of fetching the official release asset. Rebuild and
re-vendor that dist when an upstream merge adds UI features: a stale dist compiles fine and
silently hides the new backend features from the site.

Rebuild route: rebase the frontend fork's `mods` branch onto upstream `main`, then in the
frontend clone run `./build.sh --dev --no-compress --skip-i18n` (only `en` is committed under
`src/lang`, so the i18n step pulls the rest from the edge release) and copy `dist/` over
`public/dist/`, leaving out the generated `VERSION` file.

Version format: `v<upstream-base>-mod.<n>` (for example `v4.2.6-mod.1`).

- Derive `<n>` from the tag that is actually deployed: read the current tag first
  (`git -C /root/openlist-src-new describe --abbrev=0 --tags`, e.g. `v4.2.6-mod.2`) and release
  the next one (`v4.2.6-mod.3`). Never assume a fixed number.
- Bump `<n>` by one for every production release on the same upstream base. Do this
  proactively as part of the release, without waiting to be asked.
- Reset `<n>` to `1` whenever the upstream base changes, whether the mod line merged or was
  rebased onto the new release. The base wins over the bump rule: a release built on
  `v4.2.10` after a `v4.2.7` base is `v4.2.10-mod.1`, not `v4.2.7-mod.<n+1>`.
- Mod tags live in the VPS repo `/root/openlist-src-new` (the local repo usually carries only
  upstream tags), so always read the tag there, not locally.

The production build happens on the VPS in `/root/openlist-src-new`, a standalone git repo
refreshed from a deploy tarball. `build.sh` derives the reported version from
`git describe --abbrev=0 --tags`, so the tag must exist in that repo before building, or the
site reports the nearest tag git still reaches instead (`v0.0.0` only when the repo has no tag
at all).

Standard release process:

1. Commit the changes on the `mods` branch and push to `vibecoder11200/OpenList`
   (and to `vibecoder11200/OpenList-Frontend` when frontend sources changed).
2. Create the deploy archive with LF endings preserved:
   `git -c core.autocrlf=false -c core.eol=lf archive --format=tar.gz -o openlist-src-deploy.tar.gz HEAD`
3. Copy it to the VPS, extract into `/root/openlist-src-new`, then `git add -A` and commit.
4. Tag the release in that repo: `git tag v<base>-mod.<n+1>` on an unchanged upstream base, or
   `git tag v<base>-mod.1` when the base changed (delete and re-create the tag only when the
   release itself is being redone).
5. Build: `docker build -t openlist-patched:latest .`, then deploy:
   `cd /opt/openlist && docker compose up -d`.
6. Verify: `docker exec openlist /opt/openlist/openlist version` reports the new tag, then
   smoke-test the changed features. Keep the previous image tag
   (`openlist-patched:backup-<date>`) for rollback.

## Patched gofakes3 Dependency

`go.mod` requires `github.com/vibecoder11200/gofakes3`, a fork of the upstream
S3 server library, instead of `OpenListTeam/gofakes3`. The fork carries two
commits on top of upstream `v0.8.3`: the SigV4 tolerance (verification retries
an `Accept-Encoding` a reverse proxy rewrote or stripped, and accepts a signature
computed for HEAD arriving as GET — Cloudflare does both to requests through the
tunnel, which broke rclone's post-upload HeadObject) and the module-path rename
the public proxy requires. The tolerance is read-only: the method retry fires
only for a GET that substitutes HEAD, so no write can be replayed.

`v0.8.3` also adds per-object locks upstream did not have in the pinned base: a
GET or HEAD of a key waits while a PUT to that key streams. That is fine for new
uploads and only shows up when overwriting an object that someone is streaming;
if that ever bites, pin the fork to the pre-lock base and carry the tolerance
patch alone.

The fork declares its own module path, so `go.mod` lists it directly and there
is no `replace` directive; the twelve import lines in `server/s3` use the fork
path for that reason. To bump:

1. In the fork, `git merge v<upstream-tag>`, resolve anything in `signature/`,
   then tag `v<upstream-tag>-mods.<n>` and push.
2. Update the require line in `go.mod` to the new tag, run `go mod tidy`.
3. `go build ./...` and `go test ./server/s3/...` — the proxy tolerance has
   integration tests there.

## MediaFire Farm Layout (as of 2026-10-12)

Prod = Drive Hub site above (admin API `localhost:5244` on the VPS; local tools
tunnel it as `localhost:15244`; S3 gateway is `localhost:5246` / tunneled `15246`,
publicly `https://s3.helloworld.io.vn`). rclone remote name: `drivehub-s3`.

- 442 MediaFire storages mounted (`/mf/mf18` … `/mf/mf529`), DB of accounts and
  cookies is `D:\mediafire\mediafire_ref.db` (column `liveness` written by
  `mf_check.py`). Only `liveness='alive'` accounts join aliases.
- 5 working alias groups, split in ID-order blocks (alive-only, sorted by
  account id), buckets on the S3 gateway:
  `mf1→/mf/auto1` (100 acc, mf18–mf124), `mf2→/mf/auto2` (100, mf125–mf224),
  `mf3→/mf/auto3` (100, mf225–mf329), `mf4→/mf/auto4` (100, mf330–mf473),
  `mf5→/mf/auto5` (42, mf475–mf529; ~58 free slots — append new/revived
  accounts here; when enough accumulate, re-run a full block split — cheap,
  folders live on the accounts, no reseeding needed).
- `/mf/auto` (bucket `mf`, legacy `mfauto`) is a SPARE: points at one account
  only, not used for uploads. Do not add accounts to it without asking.
- Alias policies: read `first`, write `first`, put `quota`. Consequence: a NEW
  folder must be pre-created (seeded) on many accounts before uploading or all
  files concentrate on the first healthy account. `Videos/Moi` is already seeded
  on every alive account; use `mf_seed_folder.py` for other folders (it accepts
  `--alias /mf/auto2..5` and `all`).
- Tools (in `D:\mediafire\tools`, run with SSH tunnel up):
  `mf_check.py` (liveness + camoufox relogin), `mf_update_cookies.py` (push
  refreshed cookies), `mf_add_to_openlist.py` (mount new accounts, idempotent),
  `mf_split_aliases.py` (re-balance groups; re-runnable, re-reads DB liveness),
  `mf_seed_folder.py` (seed a folder across accounts/groups).
- Never mass-list or mass-scan all 400+ accounts for fun: each alias op fans out
  N MediaFire calls from one IP; scanning the whole farm from a bad IP gets
  logins flagged (a changed client IP once "revived" 60+ accounts that were
  marked dead — verdicts can be IP-poisoned, retry before declaring death).
- The S3 gateway answers `503 ServiceUnavailable` until every storage finishes
  loading. Storages load three at a time; the full 448-storage load measured 55
  seconds, but that is because MediaFire answered each mint in well under a
  second — the day before, mints took 6-7 seconds and the same farm would have
  needed tens of minutes. Anything probed inside that window is meaningless:
  before that gate existed an upload was answered with 200 and then never
  persisted, and deletes failed with 500. Wait for a real response (`403`
  anonymously) before testing S3.
- Farm health after the 2026-11-30 mass relogin: 442 of 448 storages report WORK, 6
  still fail session mint. Every one of the 403 failures that day was an expired
  cookie, not an IP block — replaying the same cookies from the local machine
  returned error 2007 too. Relogin throughput is not the lever, concurrency is:
  4 browsers recovered 171 of 403, and six spaced passes with 2 browsers recovered
  114, 62, 28, 12, 5 and 5 of the remainder. The stragglers fail inside browser login
  (`Login form not found`) or keep getting 2007 after a successful login, so retry
  them in small spaced batches on later days before writing them off. 22–26, 28 and
  101 have stayed blocked across many rounds; 25 and 28 are also unverified-email
  (PENDING), so a manual web login may show a verification prompt. 401 stays mounted
  and listed in its group — the alias driver skips non-WORK members, so it harms
  nothing while blocked.
- After running `mf_add_to_openlist.py`, pass `--alias ''` — without it the
  tool re-syncs `/mf/auto` with ALL mounts and undoes the spare.
