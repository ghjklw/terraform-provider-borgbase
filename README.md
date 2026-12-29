# Terraform BorgBase Provider

⚠️ This provider is a work in progress and may be missing functionality or have bugs ⚠️

This is a Terraform provider for [BorgBase](https://www.borgbase.com). It can currently be used to manage SSH keys and Borg repositories. Managing Restic repositories will be supported in a future version.

This is a maintained fork of [gjabell/terraform-provider-borgbase](https://github.com/gjabell/terraform-provider-borgbase), intended to restore compatibility with the current BorgBase API. Releases are published here as signed provider packages for OpenTofu. The provider address is `registry.opentofu.org/ghjklw/borgbase` once registered.

## Getting started

You will need an API key for your BorgBase account. You can create one on the [Account page](https://www.borgbase.com/account) under the "API" tab.

Once you have an API key, create a `main.tf` with the following settings:

```hcl
terraform {
  required_providers {
    borgbase = {
      source  = "registry.opentofu.org/ghjklw/borgbase"
      version = "0.2.0"
    }
  }
}

provider "borgbase" {}
```

You can also set the token via the `BORGBASE_API_TOKEN` environment variable.

After registry registration, run `tofu init` to initialize the Terraform project and provider.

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

## Local mirror packages (no registry registration)

The Validate workflow builds and verifies a Linux AMD64 provider ZIP with OpenTofu 1.13.2. A successful main run retains the package, its exact source commit, SHA-256 checksum and a native OpenTofu lock entry as an Actions artifact. PR runs test the same installation without publishing a package. No signing key or BorgBase API token is needed.

Use the artifact from a reviewed main commit, verify its ZIP against `SHA256SUMS`, and install the `mirror/` tree at the chosen local mirror location. Configure `filesystem_mirror` for `registry.opentofu.org/ghjklw/borgbase` and exclude that address from `direct` installation. Pin version `0.2.0` and commit the generated lock entry. Do not use `dev_overrides`, which bypasses normal provider checksum verification. Existing states require an explicitly reviewed `tofu state replace-provider` migration from `registry.opentofu.org/gjabell/borgbase` before any apply.

The Actions artifact is an interim distribution mechanism (90-day retention), not a provider registry or a permanent release. Keep the exact verified ZIP in the consumer's controlled provider mirror; a later build with different bytes must not silently replace a locked package.

## Releases

Publish a new immutable semantic version from reviewed main (first release: `v0.2.0`). The tag-triggered release workflow runs offline tests, then uses the existing GoReleaser configuration to publish provider ZIPs, the protocol manifest and GPG-signed SHA256 checksums. No BorgBase API token is needed.

One-time setup: configure the repository Actions secrets `GPG_PRIVATE_KEY` (armored dedicated release signing key) and `GPG_PASSPHRASE` (if protected). Never commit the private key. Submit the public signing key and repository `ghjklw/terraform-provider-borgbase` using the [OpenTofu registry submission forms](https://github.com/opentofu/registry/issues/new/choose). Once the signed release is indexed, pin the version and commit the consumer's OpenTofu dependency lock file.

Do not reuse the upstream provider address or replace an existing release. Existing state using `gjabell/borgbase` requires a reviewed provider-address migration before apply.
