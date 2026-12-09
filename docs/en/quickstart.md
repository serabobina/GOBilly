# Quickstart

This guide covers the fastest way to compile, deploy, and connect your first GOBilly agent. Ensure you have already completed the [Installation Guide](installation.md) and have the builder running.

---

## Step 1: Configure Cloud Storage

Before compiling an agent, the builder requires storage for configurations, logs, and compiled binaries.

Launch the builder (`go run ./cmd/builder`) and select **4) Set Cloud Storage**. Choose your provider:

* **Yandex Disk (Recommended):** Generate an OAuth token for the Yandex Disk REST API.
  * Guide: [How to get a Yandex OAuth token](https://yandex.ru/dev/market/partner-api/doc/en/concepts/api-key)
* **LocalStorage (Debugging only):** Saves files directly to a local `billy_storage/` directory. Ideal for testing without external cloud setup.

Enter your token when prompted. The builder verifies the token before accepting it (an invalid token can be re-entered without restarting) and saves the session locally in `.session`.

---

## Step 2: Prepare Your Bot

Create a bot to serve as your Control Channel and retrieve your personal ID:

* **Telegram:**
  1. Open [@BotFather](https://t.me/BotFather) in Telegram, create a new bot, and copy the **Bot Token**.
  2. Retrieve your numerical **Telegram User ID** (e.g., via `@userinfobot`).
* **VKontakte (VK):**
  1. Follow the [VK Bot Setup Guide](builder/vk_bot_setup.md).

---

## Step 3: Build Your First Agent (Add Branch)

A **Branch** is a build configuration with dedicated encryption keys and storage paths.

1. In the builder menu, select **2) Add branch**.
2. **Enter branch name:** Set a unique target name (e.g., `test_machine_01`). Only letters, digits, and underscores are kept; other characters are replaced with `_`.
3. **Index of control channel:** Select your platform (`Telegram Bot API` or `VK Bot API`).
4. **Enter token:** Paste your Bot Token.
5. **Enter your user ID:** Paste your numerical User ID.
6. **Proxy (optional):** You can route this channel through an HTTP/HTTPS/SOCKS5 proxy (`http://user:password@ip:port`).
7. **Obfuscation (optional):** Choose whether to build with `garble`.
8. **Debug logging (optional):** Choose whether the agent writes a debug log to `%TEMP%\billy_debug.log` (Linux: `/tmp/billy_debug.log`).

The builder compiles binaries for both Windows (`Billy.exe`) and Linux (`Billy`) from the same branch, uploads the build to your configured storage, and saves a local copy of all artifacts to `Branches/<branch_name>/`:

```
Branches/<branch_name>/
    bin/Billy              Linux binary
    bin/Billy.exe          Windows binary
    BadUSB/                BadUSB scripts for both platforms
    update/                update scripts for both platforms
```

The binaries are cross-platform: an agent built on Windows works on Linux and vice versa (remote paths are stored with forward slashes).

---

## Step 4: Deploy the Agent

Once compilation finishes:

1. **Retrieve the Agent:** Copy binaries from the `Branches/<branch_name>/bin/` output directory or download them from storage at `billy_storage/branches/<branch_hash>/bin/`.
2. **Execution:** Transfer and run the payload on the target test system.

*Note: The agent executes silently in the background, establishing persistence and initiating guard routines.*

---

## Step 5: Verify Connection

1. Open Telegram or VK and navigate to your configured bot.
2. Send the command `/start`.
3. The bot will respond with the main menu confirming: **"RAT is active!"**

Next: refer to the [Modules Reference](agent/modules_reference.md) for detailed commands, role management, and device control.
