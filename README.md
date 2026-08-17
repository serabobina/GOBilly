# GOBilly

![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux-lightgrey)
![Status](https://img.shields.io/badge/Status-Beta-orange)
![License](https://img.shields.io/badge/License-MIT-green)

⚠️ **Disclaimer:** *This project, GOBilly, was developed strictly for educational purposes, authorized security testing, and CTF (Capture The Flag) competitions. The developer is not responsible for any illegal use or damage caused by this software. Use it only on systems where you have explicit permission.*

GOBilly is an advanced, cross-platform Remote Administration Tool (RAT) and bot control framework. 

**The Origins:** GOBilly is the next-generation evolution of the original **Billy** project, which was initially written in Python. By completely rewriting the core agent (still affectionately known as *Billy*) in Go, the project now achieves true cross-platform execution, significantly better performance, and zero dependency overhead on the target machine. *Billy* is the agent, *GOBilly* is the framework.

## Table of Contents
- [Features](#features)
- [Preview](#preview)
- [Documentation](#documentation)
- [License](#license)

## Features

- 🚫 **No Port Forwarding Required**
  Operates seamlessly behind NAT and strict firewalls by utilizing external control channels.
  
- 👥 **Multi-User Access & RBAC**
  Advanced Role-Based Access Control (RBAC). Add multiple users, manage permissions, and configure custom restrictions directly through the bot interface.

- 🔀 **Cross-Platform**
  Fully supported on both Windows and Linux environments.

- 📱 **Multiple Control Channels**
  Control your agents via built-in integrations with **Telegram** and **VKontakte (VK)** bots.

- 👻 **Advanced Stealth & MITRE ATT&CK Techniques**
  Includes built-in mechanisms for process masquerading, system persistence, anti-forensics, and virtualization/sandbox evasion.

- 🦆 **BadUSB Integration**
  *(Coming soon!)*

## Preview

<p align="center">
  <img src="assets/builder.png" height="260" alt="CLI Builder">
  <img src="assets/bot_1.jpeg" height="260" alt="Bot Control 1">
  <img src="assets/bot_2.jpeg" height="260" alt="Bot Control 2">
</p>

## Documentation

Comprehensive documentation for setting up and using GOBilly can be found in the `docs/en/` directory:

*   [Installation](docs/en/installation.md) — Installing and setting builder.
*   [Quickstart](docs/en/quickstart.md) — Quick start for builder.
*   [Usage & Modules](docs/en/usage.md) — How to interact with the bot, manage users, and utilize built-in modules.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---
<p align="center">
  <b>© 2026 Serabobina</b><br>
  <i>Developed for educational and authorized testing purposes.</i>
</p>