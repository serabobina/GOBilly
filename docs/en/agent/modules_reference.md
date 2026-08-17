# GOBilly Modules Reference

## Overview

The ModCore system provides a modular architecture for handling commands, callbacks, and text-based interactions through a control channel (Telegram/VK). Each module is a self-contained unit that can include submodules, callback functions, and documentation functions.

---

## Core Concepts

| Component | Description |
|---|---|
| **Module** | Container for related functionality; can contain submodules, callback functions, and doc functions |
| **CallbackFunction** | Triggered by button presses (callback queries) |
| **DocFunction** | Triggered by commands (e.g., `/command`) |

---

## Navigation Structure (User View)

* 🏠 [Start](#root) (`/start`)
  * 📋 [Menu](#menu)
    * About
    * 🖥️ [Devices](#devices)
      * ⌨️ [Keyboard](#keyboard)
        * Press Key Combination (`/presskey`)
        * Type Text (`/text`)
        * Block Keyboard (`/block`)
      * 🖱️ [Mouse](#mouse)
        * Get Coordinates
        * Move Cursor (`/move`)
        * Left Click
        * Right Click
        * Double Click
        * Mouse Down
        * Mouse Up
        * Freeze Mouse (`/freeze`)
      * 🖥️ [Screen](#screen)
        * Get Resolution
        * Take Screenshot
      * 📷 [Camera](#camera)
        * List Cameras
        * Take Photo (`/take_photo`)
        * Record Video (`/record_video`)
      * 🎤 [Microphone](#microphone)
        * List Microphones
        * Record Microphone (`/record_microphone`)
    * ⚙️ [Settings](#settings)
      * Language
    * 📁 Files
      * Browse
      * Download (`/download`)
      * Upload (`/upload`)
      * File Info (`/fileinfo`)
    * 🖥️ [System](#system)
      * Get System Info
      * Shell (`/shell`) — text capture mode
  * 🔒 [Security](#security)
    * Self Delete (`/selfdelete`)
    * 👥 [Users](#users)
      * Add User (`/add_user`)
      * Manage Users
    * 📋 [Logs](#logs)
      * Get Logs

---

## Module Reference

### Root

**Command:** `/start`

**Purpose:** Entry point for the bot. Displays the main menu with all available modules.

---

### Menu

**Purpose:** Navigation hub. Organizes all features into a structured menu system.

**Functions:**
* **About** — Displays application information and version details.

---

### Settings

**Purpose:** Configure agent settings and preferences.

**Functions:**
* **Language** — Change the bot's interface language. Supports English, Russian, Spanish, and German.

---

### Security

**Purpose:** Security and system management operations.

**Functions:**
* **Self Delete** (`/selfdelete`) — Permanently removes the agent from the system.
* **Users** — Opens the Users submodule for managing authorized users.
* **Logs** — Opens the Logs submodule for viewing system logs.

---

### Users

**Purpose:** Manage authorized users and their permissions.

**Functions:**
* **Add User** (`/add_user <user_id>`) — Adds a new user to the system with default permissions.
* **Manage Users** — Interactive menu for managing user permissions and roles.

---

### Logs

**Purpose:** View and manage system logs.

**Functions:**
* **Get Logs** — Displays a list of available logs. Click a log to view its decrypted contents.

---

### Devices

**Purpose:** Hardware device control. Container for all device-specific submodules.

**Submodules:**
* **Keyboard** — Keyboard control operations.
* **Mouse** — Mouse control operations.
* **Screen** — Screen capture operations.
* **Camera** — Camera control operations.
* **Microphone** — Audio recording operations.

---

### Keyboard

**Purpose:** Simulate keyboard input and control.

**Functions:**
* **Press Key Combination** (`/presskey <keys>`) — Simulates pressing a key combination (e.g., `ctrl+c`, `alt+tab`).
* **Type Text** (`/text <text>`) — Types the specified text at the current cursor position.
* **Block Keyboard** (`/block <seconds>`) — Blocks keyboard input for the specified duration (1–180 seconds).

---

### Mouse

**Purpose:** Simulate mouse input and control.

**Functions:**
* **Get Coordinates** — Returns the current mouse cursor position (X, Y).
* **Move Cursor** (`/move <x> <y>`) — Moves the cursor to the specified coordinates.
* **Left Click** — Simulates a left mouse button click.
* **Right Click** — Simulates a right mouse button click.
* **Double Click** — Simulates a double left mouse click.
* **Mouse Down** — Presses and holds the left mouse button.
* **Mouse Up** — Releases the left mouse button.
* **Freeze Mouse** (`/freeze <seconds>`) — Blocks mouse movement and clicks for the specified duration (1–180 seconds).

---

### Screen

**Purpose:** Screen capture and resolution information.

**Functions:**
* **Get Resolution** — Displays the current screen resolution (width × height).
* **Take Screenshot** — Captures the full screen and sends it as an image message. Automatically installs FFmpeg if missing.

---

### Camera

**Purpose:** Camera control and media capture.

**Functions:**
* **List Cameras** — Lists all available camera devices with their IDs.
* **Take Photo** (`/take_photo <camera_id>`) — Captures a photo from the specified camera and sends it as an image.
* **Record Video** (`/record_video <camera_id> <seconds>`) — Records video from the specified camera for the given duration (1–180 seconds) and sends it as an MP4 file.

---

### Microphone

**Purpose:** Audio recording and microphone control.

**Functions:**
* **List Microphones** — Lists all available microphone devices with their IDs.
* **Record Microphone** (`/record_microphone <microphone_id> <seconds>`) — Records audio from the specified microphone for the given duration (1–180 seconds) and sends it as an MP3 file.

---

<!-- 
### Files

**Purpose:** File system operations and management.

**Functions:**
* **Browse** — Interactive file browser. Navigate directories and view file information.
* **Download** (`/download <url> <path>`) — Downloads a file from a URL to the specified local path.
* **Upload** (`/upload <path>`) — Uploads a local file to the chat. Large files are automatically sent to cloud storage.
* **File Info** (`/fileinfo <path>`) — Displays detailed information about a file (size, permissions, modification time).

---
-->

### System

**Purpose:** System information and command execution.

**Functions:**
* **Get System Info** — Displays comprehensive system information (OS, CPU, memory, disk, network, uptime, etc.).
* **Shell** (`/shell`) — Interactive shell mode. Enter commands directly, type `exit` to close.

---

## Advanced Features

### Text Capture Mode
* **Behavior:** Captures and sends any typed text.
* **Exit:** Send `exit` to terminate capture mode.

---

## Permission System

### Permission Levels

| Level | Description |
|---|---|
| **Main User** | Full access to all functions. Cannot be modified or removed. |
| **Admin** | Full access (`ALL` permission). |
| **Custom** | Granular permissions per module/function. Configured via Custom Role editor. |
| **Default** | No access (`ALL` forbidden). Assigned to new users by default. |

### Main User

The Main User is defined when the configuration is created. This user:

* Has **unrestricted access** to all modules and functions
* **Cannot** have their permissions modified or revoked
* **Cannot** be removed from the system

### Permission Resolution

Permissions are evaluated in the following order:

1. **Forbidden list** — If a permission is explicitly forbidden, access is denied.
2. **Allowed list** — If a permission is explicitly allowed, access is granted.
3. **ALL permission** — If `ALL` is in the allowed list, all actions are permitted.
4. **Default** — If no rules match, access is denied.

---

## Anti-Spam / Rate Limiting

### Overview

The system protects against spam by limiting the number of actions a user can perform per minute. **The Main User is never blocked.**

### Rules

| Parameter | Value |
|---|---|
| Max actions per minute | 20 |
| Block duration | Until 1-minute window resets |

---

## Summary of Commands

| Command | Description |
|---|---|
| `/start` | Open main menu |
| `/add_user` | Add new authorized user |
| `/selfdelete` | Uninstall agent |
| `/presskey` | Press key combination |
| `/text` | Type text |
| `/block` | Block keyboard (seconds) |
| `/move` | Move cursor to X,Y |
| `/freeze` | Freeze mouse (seconds) |
| `/take_photo` | Capture photo from camera |
| `/record_video` | Record video from camera |
| `/record_microphone` | Record audio from microphone |
| `/download` | Download file from URL |
| `/upload` | Upload file to chat |
<!-- | `/fileinfo` | Get file information | -->