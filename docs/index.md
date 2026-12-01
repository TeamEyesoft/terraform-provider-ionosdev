---
page_title: "Provider: IONOS DNS (ionosdev)"
description: |-
  Manages the DNS records of IONOS Hosting zones, through the IONOS DNS API.
---

# IONOS DNS Provider (ionosdev)

The `ionosdev` provider manages the DNS records of IONOS Hosting zones, through the
[IONOS DNS API](https://developer.hosting.ionos.com/docs/dns).

It replaces the `ionos-developer/ionosdeveloper` provider, whose repository and releases were removed. See the
[migration guide](guides/migration.md).

## Example usage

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
  api_key = var.ionos_api_key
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

## Authentication

The API key (`<prefix>.<secret>`) is created in the [IONOS Developer portal](https://developer.hosting.ionos.com/keys).
It is read from the `api_key` argument, or the `IONOS_API_KEY` environment variable:

```shell
export IONOS_API_KEY="prefix.secret"
```

## Argument reference

- `api_key` (String, Sensitive) - The IONOS API key. Defaults to the `IONOS_API_KEY` environment variable. Required.
- `url` (String) - The base URL of the DNS API. Defaults to the `IONOS_API_URL` environment variable, or
  `https://api.hosting.ionos.com/dns`.
- `auth_header` (String) - The header holding the API key. Defaults to the `IONOS_AUTH_HEADER` environment variable,
  or `X-API-Key`.

## Debugging

`IONOS_DEBUG` logs the HTTP requests and responses of the DNS API. The logs are shown with `TF_LOG`:

```shell
export TF_LOG=info
export IONOS_DEBUG=1
terraform apply
```

~> The logs contain the API key: only use `IONOS_DEBUG` to debug.
