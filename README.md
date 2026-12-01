# terraform-provider-ionosdev

Terraform provider for the DNS records of IONOS Hosting zones, through the
[IONOS DNS API](https://developer.hosting.ionos.com/docs/dns). Registry address: `teameyesoft/ionosdev`.

It replaces the `ionos-developer/ionosdeveloper` provider (0.0.1), whose repository and releases were removed: same
schema, API calls and behaviour, under new names (`ionosdev_dns_record`, `ionosdev_dns_zone`). The existing records are
moved without being recreated: see the [migration guide](docs/guides/migration.md).

```terraform
terraform {
  required_providers {
    ionosdev = {
      source  = "teameyesoft/ionosdev"
      version = "~> 0.1"
    }
  }
}

provider "ionosdev" {
  api_key = var.ionos_api_key # or IONOS_API_KEY
}

data "ionosdev_dns_zone" "selected" {
  name = "example.com"
}

resource "ionosdev_dns_record" "www" {
  zone_id = data.ionosdev_dns_zone.selected.id
  name    = "www.${data.ionosdev_dns_zone.selected.name}"
  type    = "CNAME"
  content = "www.cname.com"
  ttl     = 3600
}
```

Documentation: [provider](docs/index.md), [ionosdev_dns_record](docs/resources/dns_record.md),
[ionosdev_dns_zone](docs/data-sources/dns_zone.md).

## Differences with ionos-developer/ionosdeveloper

- New names; the legacy ones (`ionosdeveloper_dns_record`, `ionosdeveloper_dns_zone`) are still served, deprecated,
  to move the existing states.
- Records can be imported (`<zone_id>/<record_id>`).
- The record types added by the DNS API 1.0.2 are accepted: `TLSA`, `SMIMEA`, `SSHFP`, `DS`, `HTTPS`, `SVCB`, `CERT`,
  `URI`, `RP`, `LOC`, `OPENPGPKEY`.
- The TXT contents are compared locally, unquoted: the original provider relied on the normalizer endpoint, which is not
  in the API documentation anymore (1.0.2), and showed permanent diffs on the TXT records when it failed. The
  `lifecycle { ignore_changes = [content] }` workaround should not be needed anymore.
- An update always sends the `disabled` flag: the original provider sent `disabled = false` on every update, and
  re-enabled a disabled record when its `content`, `ttl` or `prio` changed.
- No crash on missing fields in the API responses, or when `name` / `content` are diffed before the provider is
  configured. Network errors are shown in the error details.

As in the original provider, the TXT contents are stored as returned by the API (quoted), and a record deleted outside
Terraform makes the refresh fail (`Unable to read record`): remove it from the state with `terraform state rm`.

## Development

Requires Go and Terraform.

```shell
make test     # runs Terraform against an in-memory fake of the IONOS API (no credentials)
make install  # installs the provider in ~/.terraform.d/plugins, to test it before a release
```

## Releases

Releases are automatic: on every push to `main`, the next [semantic version](https://semver.org) is computed from the
[Conventional Commits](https://www.conventionalcommits.org) since the last tag, the tag is pushed, and goreleaser
publishes the signed release that the Terraform Registry ingests (`.github/workflows/release.yml`).

| Commit | Release |
|---|---|
| `fix: ...`, `perf: ...` | patch: 0.1.0 → 0.1.1 |
| `feat: ...` | minor: 0.1.0 → 0.2.0 |
| `feat!: ...`, or `BREAKING CHANGE: ...` in the body | major: 0.1.0 → 1.0.0 |
| `docs:`, `chore:`, `ci:`, `test:`, `refactor:`, `build:` | none |

The PRs are squash-merged, so their title (checked by `.github/workflows/pr-title.yml`) is the commit message. The first
`feat:` commit releases `v0.1.0`. A failed release is re-run from *Actions → Release → Run workflow*, with its tag.

### Setup (once)

1. Create a GPG key (RSA, without expiry is simpler), e.g. `gpg --full-generate-key`.
2. Repository secrets (*Settings → Secrets and variables → Actions*):
   - `GPG_PRIVATE_KEY`: `gpg --armor --export-secret-keys <key id>`
   - `PASSPHRASE`: its passphrase
3. *Settings → Actions → General → Workflow permissions*: *Read and write permissions* (the release workflow pushes the
   tags).
4. *Settings → General → Pull Requests*: allow squash merging only, with *Default commit message: Pull request title*.
5. On [registry.terraform.io](https://registry.terraform.io): sign in with GitHub, add the public key
   (`gpg --armor --export <key id>`) in *User settings → Signing keys* for the `TeamEyesoft` namespace, then
   *Publish → Provider* and select `TeamEyesoft/terraform-provider-ionosdev`. The registry ingests the next releases
   through its GitHub webhook.

## License

MPL-2.0, as the original provider.
