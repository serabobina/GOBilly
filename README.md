# GOBilly

![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux-lightgrey)
![Status](https://img.shields.io/badge/Status-Beta-orange)
![License](https://img.shields.io/badge/License-MIT-green)

<div align="right">
  Language: <b>English</b> | <a href="README_ru.md">Russian</a>
</div>

**Disclaimer:** *This project, GOBilly, was developed strictly for educational purposes, authorized security testing, and CTF (Capture The Flag) competitions. The developer is not responsible for any unauthorized use or damage caused by this software. Use it exclusively on systems where you have explicit permission.*

GOBilly is a modular, cross-platform Remote Administration Tool (RAT) and bot control framework.

**The Origins:** GOBilly is the Go-based rewrite of the original Python-based **Billy** project. Migrating the core agent (*Billy*) to Go provides cross-platform execution, lower footprint, and zero external dependency requirements on target systems. *Billy* serves as the agent; *GOBilly* is the central framework.

---

## Table of Contents
* [Features](#features)
* [Preview](#preview)
* [Documentation](#documentation)
* [License](#license)

---

## Features

* **No Port Forwarding Required**
  Communicates through external control channels (bot APIs), operating behind NAT and strict firewalls.

* **Multi-User Access and RBAC**
  Role-Based Access Control allowing multiple operator profiles with granular per-command restrictions.

* **Cross-Platform Builds**
  One branch compiles native agents for both Windows and Linux. Binaries are cross-platform: an agent built on Windows runs on Linux and vice versa.

* **Proxy Support**
  Control channels can be routed through HTTP, HTTPS, or SOCKS5 proxies.

* **Multiple Control Channels**
  Integrations for **Telegram** and **VKontakte (VK)** bot APIs.

* **Stealth and Evasion**
  Built-in support for process masquerading, persistence mechanisms, anti-forensics, and sandbox detection.

* **Encrypted Storage**
  Configurations and logs are encrypted (AES-256-GCM with PBKDF2-derived keys) in cloud storage; each branch gets isolated keys.

* **Optional Obfuscation**
  Agent binaries can be obfuscated with `garble` at build time; a debug-log build mode is available for testing.

* **Agent Updates**
  Update the agent remotely by sending a builder-generated update script — the agent downloads the new binary and replaces itself.

* **Languages**
  English and Russian interface.

* **BadUSB Integration**
  The builder generates ready-to-use BadUSB scripts (DuckyScript-style) for each branch and platform.

---

## Preview

<p align="center">
  <img src="assets/builder.png" height="260" alt="CLI Builder">
  <img src="assets/bot_1.jpeg" height="260" alt="Bot Control 1">
  <img src="assets/bot_2.jpeg" height="260" alt="Bot Control 2">
</p>

---

## Documentation

* [Installation Guide](docs/en/installation.md) — Dependencies, environment configuration, and toolchain setup.
* [Quickstart Guide](docs/en/quickstart.md) — Fast deployment workflow and storage configuration.
* [Builder Reference](docs/en/builder/builder_reference.md) — Interactive menu and CLI commands of the builder.
* [Modules and Usage](docs/en/agent/modules_reference.md) — Complete command list, permission structure, and module specifications.
* [VK Bot Setup](docs/en/builder/vk_bot_setup.md) — Creating and configuring a VKontakte community bot.

---

## License

Distributed under the MIT License. See [LICENSE](LICENSE) for details.

---

<p align="center">
  <b>© 2026 Serabobina</b><br>
  <i>Developed for educational and authorized testing purposes.</i>
</p>
