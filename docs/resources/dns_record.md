---
page_title: "ionosdev_dns_record Resource - ionosdev"
subcategory: ""
description: |-
  Manages a DNS record of an IONOS zone.
---

# ionosdev_dns_record (Resource)

Manages a DNS record of an IONOS zone.

## Example usage

```terraform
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

resource "ionosdev_dns_record" "mx" {
  zone_id = data.ionosdev_dns_zone.selected.id
  name    = data.ionosdev_dns_zone.selected.name
  type    = "MX"
  content = "mx00.ionos.fr"
  ttl     = 3600
  prio    = 10
}
```

## Argument reference

Required:

- `zone_id` (String) - The ID of the zone that contains the record. Changing it creates a new record.
- `name` (String) - The record name. Must be absolute (e.g. `www.example.com`), without trailing dot. Changing it
  creates a new record.
- `type` (String) - The record type (case-insensitive): `A`, `AAAA`, `CNAME`, `MX`, `NS`, `SOA`, `SRV`, `TXT`,
  `CAA`, `TLSA`, `SMIMEA`, `SSHFP`, `DS`, `HTTPS`, `SVCB`, `CERT`, `URI`, `RP`, `LOC` or `OPENPGPKEY`. Changing it creates
  a new record.
- `content` (String) - The record data, whose meaning depends on the type. For `MX` and `SRV` records, the exchange
  / target field.
- `ttl` (Number) - The time-to-live of the record, in seconds (at least 60).

Optional:

- `prio` (Number) - The preference of `MX` and `SRV` records, from 0 to 65535. Defaults to `0`.
- `disabled` (Boolean) - When `true`, the record is not visible in DNS. Defaults to `false`.

The API normalizes the records: such differences do not cause changes.

- `name`: compared case-insensitively.
- `content` of the TXT records: stored as returned by the API, quoted (`"v=spf1 -all"`), possibly split in several strings
  for the long ones (e.g. DKIM keys). The configuration is compared to the value of these strings: it is
  written unquoted (`v=spf1 -all`), in one string.
- Other differences are checked with the normalizer of the API, when available.

## Attribute reference

- `id` (String) - The ID of the record.

## Import

A record is imported from `<zone_id>/<record_id>`:

```terraform
import {
  to = ionosdev_dns_record.www
  id = "11af3414-ebba-11e9-8df5-66fbe8a334b4/22af3414-abbe-9e11-5df5-66fbe8e334b4"
}
```

```shell
terraform import ionosdev_dns_record.www 11af3414-ebba-11e9-8df5-66fbe8a334b4/22af3414-abbe-9e11-5df5-66fbe8e334b4
```
