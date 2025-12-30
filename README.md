# VCENTER-SSHCONFIG

vcenter-sshconfig is a small HTTP service that generates an SSH config file based on vCenter API data and query parameters.

It allows you to dynamically generate SSH configurations for different users and environments (e.g. `prod`, `beta`) without maintaining static SSH config files.

---

## Features

- Generate SSH config via HTTP API
- Filter hosts by environment
- User-specific SSH config generation

---

## Usage

### Get SSH config for all environments

```sh
curl "https://127.0.0.1:8080/sshconfig?user=your_user"
```

### Get SSH config for a specific environment

```sh
curl "https://127.0.0.1:8080/sshconfig?user=your_user&env=prod"
```

---

## Query Parameters

| Parameter | Required | Description |
|---------|----------|-------------|
| `user`  | ✅ Yes   | Username used in the generated SSH config |
| `env`   | ❌ No    | Environment name defined in `config.yml` (e.g. `prod`, `beta`). Defaults to `all` |

---

## Configuration

An example configuration file is available here:

👉 [`config.yml.example`](./config.yml.example)

### Configuration Rules

- The configuration file **must** be located in the root of the project, named `config.yml`
- Environments defined in `config.yml` are used for filtering (`env` query parameter)

```
vcenter-config
```

---

## Example Output

The service returns a valid OpenSSH-compatible config that can be directly appended to or used as your `~/.ssh/config`.

---

## License

MIT
