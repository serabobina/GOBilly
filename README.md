# GOBilly

![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux-lightgrey)
![Status](https://img.shields.io/badge/Status-Beta-orange)
![License](https://img.shields.io/badge/License-MIT-green)

<div align="right">
  Language: <b>English</b> | <a href="README_ru.md">Русский</a>
</div>

⚠️ **Disclaimer:** *This project, GOBilly, was developed strictly for educational purposes, authorized security testing, and CTF (Capture The Flag) competitions. The developer is not responsible for any unauthorized use or damage caused by this software. Use it exclusively on systems where you have explicit permission.*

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

* 🚫 **No Port Forwarding Required**  
  Communicates through external control channels, operating behind NAT and strict firewalls.

* 👥 **Multi-User Access & RBAC**  
  Role-Based Access Control allowing multiple operator profiles with granular per-command restrictions.

* 🔀 **Cross-Platform Support**  
  Native compilation targets for both Windows and Linux environments.

* 📱 **Multiple Control Channels**  
  Integrations for **Telegram** and **VKontakte (VK)** bot APIs.

* 👻 **Stealth & Evasion**  
  Built-in support for process masquerading, persistence mechanisms, anti-forensics, and sandbox detection.

* 🌐 **Languages**  
  Support for various languages. 

* 🦆 **BadUSB Integration**  
  *(Planned feature)*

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
* [Builder Reference](docs/en/builder/builder_reference.md) — Description of builder functions.
* [Modules & Usage](docs/en/agent/modules_reference.md) — Complete command list, permission structure, and module specifications.

---

## License

Distributed under the MIT License. See [LICENSE](LICENSE) for details.

---

<p align="center">
  <b>© 2026 Serabobina</b><br>
  <i>Developed for educational and authorized testing purposes.</i>
</p>