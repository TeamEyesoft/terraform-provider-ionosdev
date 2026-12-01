---
page_title: "Migrating from ionos-developer/ionosdeveloper"
subcategory: ""
description: |-
  Moving the existing records of the ionos-developer/ionosdeveloper provider to ionosdev, without recreating them.
---

# Migrating from ionos-developer/ionosdeveloper

The `ionos-developer/ionosdeveloper` provider (0.0.1) was removed from GitHub: its binaries cannot be downloaded
anymore. `ionosdev` has the same schema, API calls and behaviour, with its own names:

| ionos-developer/ionosdeveloper | teameyesoft/ionosdev |
|---|---|
| `provider "ionosdeveloper"` | `provider "ionosdev"` |
| `ionosdeveloper_dns_record` | `ionosdev_dns_record` |
| `data "ionosdeveloper_dns_zone"` | `data "ionosdev_dns_zone"` |

The existing records are moved in the states with `moved` blocks (Terraform >= 1.8), without being recreated.
Terraform needs the provider of the source resources to move them: it is either replaced in the states first
(option 1), or this provider is installed under the legacy address (option 2). In both cases, `ionosdev` also
serves the legacy names `ionosdeveloper_dns_record` / `ionosdeveloper_dns_zone` (deprecated) for the move.

## 1. Configuration

Rename the provider, resources and data sources, and add a `moved` block per resource (`count` / `for_each`
instances are moved with their resource):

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

resource "ionosdev_dns_record" "www" {
  # unchanged arguments
}

moved {
  from = ionosdeveloper_dns_record.www
  to   = ionosdev_dns_record.www
}
```

For a record in a child module, the `moved` block is written in that module.

## 2a. Option 1: replace the provider in the state

Run once per state, before the plan:

```shell
terraform state replace-provider \
  registry.terraform.io/ionos-developer/ionosdeveloper \
  registry.terraform.io/teameyesoft/ionosdev
# Terragrunt
terragrunt state replace-provider -auto-approve \
  registry.terraform.io/ionos-developer/ionosdeveloper \
  registry.terraform.io/teameyesoft/ionosdev
```

## 2b. Option 2: no state command

Install this provider under the legacy address in the
[implied local mirror](https://developer.hashicorp.com/terraform/cli/config/config-file#implied-local-mirror-directories)
of the machine running Terraform (e.g. a CI image), from a clone of this repository:

```shell
make legacy-mirror                                 # dist/legacy-plugins, for every platform
cp -R dist/legacy-plugins/. ~/.terraform.d/plugins # or /usr/local/share/terraform/plugins
```

and keep the legacy provider declared and configured until every state is migrated:

```terraform
terraform {
  required_providers {
    ionosdev = {
      source  = "teameyesoft/ionosdev"
      version = "~> 0.1"
    }
    ionosdeveloper = {
      source  = "ionos-developer/ionosdeveloper"
      version = "0.0.1"
    }
  }
}

provider "ionosdeveloper" {
  api_key = var.ionos_api_key
}
```

A `.terraform.lock.hcl` holding the hashes of the original binaries fails with a checksum mismatch: remove its
`ionos-developer/ionosdeveloper` block before `terraform init`.

## 3. Plan and apply

```text
  # ionosdeveloper_dns_record.www has moved to ionosdev_dns_record.www

Plan: 0 to add, 0 to change, 0 to destroy.
```

Once every state is migrated, remove the `moved` blocks, and the legacy provider (option 2).

## Alternative: import

The records can also be imported (`<zone_id>/<record_id>`), after removing the legacy resources from the states
(`terraform state rm`). See [ionosdev_dns_record](../resources/dns_record.md#import).
