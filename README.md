# Cloud-config to Butane Transpiler

This is a targeted transpiler built in Go that converts cloud-config (cloud-init) YAML into Butane YAML. Its primary goal is to support ClusterAPI worker node provisioning on Flatcar Container Linux by translating the typical cloud-init structures produced by the wider ecosystem into Butane, which Flatcar uses natively for provisioning (Ignition).

## Supported Fields

The transpiler deliberately implements the minimum functionality needed for ClusterAPI. It maps the following fields:

- **`users`**: Transpiled to `passwd.users`. SSH keys, primary groups, system user flags, and supplementary groups are supported.
- **`groups`**: Transpiled to `passwd.groups`. Both string and dictionary definitions are accepted.
- **`write_files`**: Transpiled to `storage.files`. File paths, contents, owner/group mappings, and permissions (e.g. `0644`) are handled.
- **Systemd Units**: Cluster API often creates systemd units by writing to `/etc/systemd/system/`. The transpiler detects `write_files` items with this path and automatically transforms them into native `systemd.units` within the Butane configuration.
- **Certificates**: Certificates defined via `write_files` are safely passed through to `storage.files`.

## Known Limitations & Non-Goals

- **`runcmd` / `bootcmd`**: Cloud-init supports running arbitrary shell commands during boot. Butane/Ignition does not support this natively. If your CAPI provider relies heavily on `runcmd`, you must first convert those into systemd oneshot services via `write_files`, which the transpiler can then handle.
- **Network Configuration**: Cloud-init's v1/v2 network configs are not supported by this transpiler.
- **Advanced systemd directives**: Only the `name`, `enabled` (defaulting to true), and `contents` fields are generated. Drop-ins are not currently supported by the transpiler logic.

## Usage

Build the binary:
```bash
go build -o cctranspiler ./cmd/transpiler
```

Run against a file:
```bash
./cctranspiler input.yaml > output.bu
```

Run via stdin:
```bash
cat input.yaml | ./cctranspiler - > output.bu
```
