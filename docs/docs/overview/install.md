# Install

You can use `cxcli` by installing a pre-compiled binary (in several ways), using Docker, or compiling it from source. In the below sections, you can find the steps for each approach.

## Install a pre-compiled binary

### homebrew tap
Install the Dialogflow CX CLI:
```sh
brew install xavidop/tap/cxcli
```

### snapcraft

```sh
sudo snap install cxcli
```

### scoop

```powershell
scoop bucket add cxcli https://github.com/xavidop/scoop-bucket.git
scoop install cxcli
```

### chocolatey

```powershell
choco install cxcli
```

### apt

```sh
echo 'deb [trusted=yes] https://apt.fury.io/xavidop/ /' | sudo tee /etc/apt/sources.list.d/cxcli.list
sudo apt update
sudo apt install cxcli
```


### yum

```sh
echo '[cxcli]
name=Dialogflow CX CLI Repo
baseurl=https://yum.fury.io/xavidop/
enabled=1
gpgcheck=0' | sudo tee /etc/yum.repos.d/cxcli.repo
sudo yum install cxcli
```

### aur

```sh
yay -S cxcli-bin
```

### nix

#### nixpkgs

```bash
nix-env -iA cxcli
```

!!! info
    The [package in nixpkgs](https://github.com/NixOS/nixpkgs/blob/master/pkgs/tools/misc/cxcli/default.nix)
    might be slightly outdated, as it is not updated automatically.
    Use our NUR to always get the latest updates.

#### nur

First, you'll need to add our [NUR](https://github.com/xavidop/nur) to your nix configuration.
You can follow the guides
[here](https://github.com/nix-community/NUR#installation).

Once you do that, you can install the packages.

```nix
{ pkgs, lib, ... }: {
    home.packages = with pkgs; [
    nur.repos.xavidop.cxcli
    ];
}
```

### deb, rpm and apk packages

Download the `.deb`, `.rpm` or `.apk` packages from the [OSS releases page][releases] and install them with the appropriate tools.

### go install

```sh
go install github.com/xavidop/dialogflow-cx-cli@latest
```

### bash script

```sh
curl -sfL https://cxcli.xavidop.me/static/run | bash
```

#### Additional Options
You can also set the `VERSION` variable to specify
a version instead of using latest.

You can also pass flags and args to cxcli:

```bash
curl -sfL https://cxcli.xavidop.me/static/run |
    VERSION=__VERSION__ bash -s -- version
```

!!! tip
    This script does not install anything, it just downloads, verifies and
    runs cxcli.
    Its purpose is to be used within scripts and CIs.

### manually

Download the pre-compiled binaries from the [releases page][releases] and copy them to the desired location.


## Verifying the artifacts

### binaries

All artifacts are checksummed, and the checksum file is signed with [cosign][].

1. Download the files you want along with the `checksums.txt` and `checksums.txt.sigstore.json` files from the [releases][releases] page:
    ```sh
    wget https://github.com/xavidop/dialogflow-cx-cli/releases/download/__VERSION__/checksums.txt
    wget https://github.com/xavidop/dialogflow-cx-cli/releases/download/__VERSION__/checksums.txt.sigstore.json
    ```
1. Verify the signature:
    ```sh
    cosign verify-blob \
    --bundle checksums.txt.sigstore.json \
    --certificate-identity-regexp '^https://github.com/xavidop/dialogflow-cx-cli/\.github/workflows/release_build\.yml@refs/tags/' \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com \
    checksums.txt
    ```

    !!! info
        Releases up to `v1.239.0` were signed with an older version of cosign. They have the `checksums.txt.pem` and `checksums.txt.sig` files instead of the bundle, and you verify them by replacing the `--bundle` flag with `--certificate checksums.txt.pem --signature checksums.txt.sig`.

1. If the signature is valid, you can then verify the SHA256 sums match with the downloaded binary:
    ```sh
    sha256sum --ignore-missing -c checksums.txt
    ```

### docker images

Our Docker images are signed with [cosign][].

Verify the signatures:

```sh
cosign verify \
--certificate-identity-regexp '^https://github.com/xavidop/dialogflow-cx-cli/\.github/workflows/release_build\.yml@refs/tags/' \
--certificate-oidc-issuer https://token.actions.githubusercontent.com \
xavidop/cxcli
```

## Running with Docker

You can also use `cxcli` within a Docker container.
To do that, you'll need to execute something more-or-less like the examples below.

Registries:

- [`xavidop/cxcli`](https://hub.docker.com/r/xavidop/cxcli)
- [`ghcr.io/xavidop/cxcli`](https://github.com/xavidop/dialogflow-cx-cli/pkgs/container/cxcli)

Example usage:

```sh
docker run --rm \
    xavidop/cxcli cxcli version
```

Note that the image will almost always have the last stable Go version.

If you need other packages and dependencies, you are encouraged to keep your own image. You can
always use cxcli's [own Dockerfile][dockerfile] as a starting point and iterate on that.

[dockerfile]: https://github.com/xavidop/dialogflow-cx-cli/blob/master/Dockerfile
[releases]: https://github.com/xavidop/dialogflow-cx-cli/releases
[cosign]: https://github.com/sigstore/cosign

## Compiling from source

Here you have two options:

If you want to contribute to the project, please follow the
steps on our [contributing guide](/community/contributing/).

If you just want to build from source for whatever reason, follow these steps:

**clone:**

```sh
git clone https://github.com/xavidop/dialogflow-cx-cli
cd dialogflow-cx-cli
```

**get the dependencies:**

```sh
go mod tidy
```

**build:**

```sh
go build -o cxcli .
```

**verify that it works:**

```sh
./cxcli version
```
