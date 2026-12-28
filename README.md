# Terraform BorgBase Provider

⚠️ This provider is a work in progress and may be missing functionality or have bugs ⚠️

This is a Terraform provider for [BorgBase](https://www.borgbase.com). It can currently be used to manage SSH keys and Borg repositories. Managing Restic repositories will be supported in a future version.

This is a maintained fork of [gjabell/terraform-provider-borgbase](https://github.com/gjabell/terraform-provider-borgbase), intended to restore compatibility with the current BorgBase API. Versioned Linux AMD64 provider packages are published as GitHub release assets. Install them through a native OpenTofu filesystem mirror; no provider registry or GPG signing key is required.

## Getting started

You will need an API key for your BorgBase account. You can create one on the [Account page](https://www.borgbase.com/account) under the "API" tab.

Once you have an API key, create a `main.tf` with the following settings:

```hcl
terraform {
  required_providers {
    borgbase = {
      source  = "github.com/ghjklw/borgbase"
      version = "= 0.2.0"
    }
  }
}

provider "borgbase" {}
```

You can also set the token via the `BORGBASE_API_TOKEN` environment variable.

Download the versioned ZIP into a packed filesystem mirror, for example `~/.local/share/opentofu/plugins/github.com/ghjklw/borgbase/terraform-provider-borgbase_0.2.0_linux_amd64.zip`. Configure OpenTofu's CLI configuration (or use `TF_CLI_CONFIG_FILE`) with:

```hcl
provider_installation {
  filesystem_mirror {
    path    = "/absolute/path/to/mirror"
    include = ["github.com/ghjklw/borgbase"]
  }
  direct {
    exclude = ["github.com/ghjklw/borgbase"]
  }
}
```

The mirror path must contain the `github.com/ghjklw/borgbase/` directory. After reviewing the release and checksum, run `tofu providers lock -fs-mirror=/absolute/path/to/mirror -platform=linux_amd64 github.com/ghjklw/borgbase` and commit `.terraform.lock.hcl`. Subsequent CI/CD installs should use `tofu init -lockfile=readonly`. The committed lock is the independent integrity pin; the checksum published alongside the ZIP alone is not a signature.

### Creating an SSH key

Create a new SSH key resource:

```hcl
resource "borgbase_ssh_key" "test" {
	name       = "test"
	public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIBAt/X37WDQ3cNPEVHQBsW3lH7XPeea5rUoeXuhoTkzR user@hostname"
}
```

And add it your account by running `terraform apply`.

You can also import an existing key using:

```shell
$ terraform import borgbase_ssh_key.test "key name in borgbase"
```

### Creating a Borg repository

Create a new SSH key data source and Borg repository resource:

```hcl
data "borgbase_ssh_key" "test" {
	name = "test"
}

resource "borgbase_borg_repo" "test" {
	name             = "test"
	full_access_keys = [data.borgbase_ssh_key.test.id]
	region           = "eu"
}
```

And add it your account by running `terraform apply`.

You can also import an existing repository using:

```shell
$ terraform import borgbase_borg_repo.test "repository name in borgbase"
```

See the [documentation](docs/resources/borg_repo.md) for a full list of available repository options.

## Contributing

Clone the project and build:

```shell
$ git clone https://github.com/ghjklw/terraform-provider-borgbase
$ cd terraform-provider-borgbase
$ make
```

Running the acceptance tests requires a BorgBase API key, as the tests interact with the actual BorgBase backend. **Please double check the test resource names to ensure they don't conflict with resources in your account!** Otherwise you may end up losing data.

```shell
$ export BORGBASE_API_TOKEN="your token here"
$ make testacc
```

To build the docs after changing one of the examples, run `make docs`.

## Releases

Tag reviewed main with a new semantic version (first release: `v0.2.0`). GitHub Actions runs offline tests, builds the provider using `make package VERSION=0.2.0`, and publishes a ZIP plus its SHA256 checksum to the GitHub release. CI also verifies the native mirror installation and provider schema. No BorgBase API token, registry submission or signing secret is needed.

Never replace an existing release asset. Existing state using `gjabell/borgbase` requires a reviewed provider-address migration before apply.
