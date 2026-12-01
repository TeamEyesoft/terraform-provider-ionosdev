---
page_title: "ionosdev_dns_zone Data Source - ionosdev"
subcategory: ""
description: |-
  Finds an IONOS DNS zone from its name.
---

# ionosdev_dns_zone (Data Source)

Finds an IONOS DNS zone from its name.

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
```

## Argument reference

- `name` (String) - The name of the zone (e.g. `example.com`). Required.

## Attribute reference

- `id` (String) - The ID of the zone.
