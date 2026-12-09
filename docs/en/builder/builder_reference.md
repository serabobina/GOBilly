# CLI Builder Guide

The GOBilly Builder is an interactive command-line interface used to manage cloud storage, builds, and compilation settings. It also has a non-interactive command mode for scripting.

---

## Interactive Mode

Launch without arguments to get the menu:

```bash
go run ./cmd/builder
```

### 1. Get Branches

Displays all active target builds (branches) hosted in your cloud storage.

1. Select **Get Branches**.
2. The builder queries your storage and lists all existing configurations.
3. Output includes the branch name, remote cloud directory, and creation timestamp.

### 2. Add Branch

Creates a new build profile with isolated encryption keys, configurations, and compiled binaries.

1. Select **Add Branch** from the main menu.
2. **Enter branch name:** Provide an identifier (e.g., `test_target_1`). Only letters, digits, and underscores are kept; other characters are replaced with `_`.
3. **Select Control Channel:** Choose your communication channel (Telegram Bot API or VK Bot API).
4. **Enter Bot Token:** Input your bot's API token.
5. **Enter Main User ID:** Provide your personal account ID to assign primary administrator rights.
6. **Proxy (optional):** Route the control channel through an HTTP/HTTPS/SOCKS5 proxy.
7. **Obfuscation (optional):** Build with `garble`.
8. **Debug logging (optional):** Agent writes a debug log next to the temp directory (`billy_debug.log`).
9. **Compilation & Upload:** The builder encrypts configuration data, compiles payloads for Linux (`Billy`) and Windows (`Billy.exe`) — with or without `garble` — and uploads artifacts to storage.

Build artifacts are also saved locally under `Branches/<branch_name>/` (`bin/`, `BadUSB/`, `update/`).

### 3. Delete Branch

Removes an existing target build and purges remote assets.

1. Select **Delete Branch**.
2. Locate the target from the numbered branch list.
3. Enter the index of the branch to remove.
4. The builder permanently deletes remote binaries, session data, and logs from cloud storage, updating the master index. The local `Branches/<name>/` copy is removed as well.

### 4. Set Cloud Storage

Configures backend storage for builds, encrypted configurations, and runtime logs. Must be configured before generating branches.

1. Select **Set Cloud Storage** from the main menu.
2. Choose a storage backend:
   * `LocalStorage` — Local filesystem storage (for debugging).
   * `YandexDisk` — Remote Yandex Disk REST API storage (recommended).
3. Enter your **Cloud Storage Token**:
   * *Yandex Disk:* Provide an OAuth application token with REST API permissions. An invalid token is rejected and can be re-entered immediately.
4. The verified session token is cached locally in `.session`.

---

## Command Mode (Non-Interactive)

The builder supports direct commands for scripting and automation. Run from the project root as `go run ./cmd/builder <command>` (or via the compiled binary).

### branch get

Lists all branches with their paths and creation timestamps.

```bash
go run ./cmd/builder branch get
```

### branch add

Creates a branch without interactive prompts.

```bash
go run ./cmd/builder branch add \
    --name test_target_1 \
    --channel 1 \
    --token "<bot_token>" \
    --user-id "<your_id>" \
    [--proxy "http://user:pass@ip:port"] \
    [--obfuscate] \
    [--debug]
```

Flags:
* `--name` (required): Branch name.
* `--channel` (required): Control channel index, `1` = Telegram Bot API, `2` = VK Bot API.
* `--token` (required): Bot token.
* `--user-id` (required): Main user ID.
* `--proxy` (optional): Proxy URL (http/https/socks5).
* `--obfuscate` (optional): Build with garble.
* `--debug` (optional): Enable debug logging in the agent.

### branch delete

Deletes a branch by name.

```bash
go run ./cmd/builder branch delete --name test_target_1
```

### storage set

Configures cloud storage non-interactively.

```bash
go run ./cmd/builder storage set --name YandexDisk --token "<oauth_token>"
```

* `--name` (required): Storage backend name (`LocalStorage` or `YandexDisk`).
* `--token` (required): Storage token. Validated before saving.

### help

Prints the command overview:

```bash
go run ./cmd/builder help
```
