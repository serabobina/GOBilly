# CLI Builder Guide

The GOBilly Builder is an interactive command-line interface used to manage cloud storage, builds, and compilation settings.

---

## 1. Get Branches

Displays all active target builds (branches) hosted in your cloud storage.

1. Select **Get Branches**.
2. The builder queries your storage and lists all existing configurations.
3. Output includes the branch name, remote cloud directory, and creation timestamp.

---

## 2. Add Branch

Creates a new build profile with isolated encryption keys, configurations, and compiled binaries.

1. Select **Add Branch** from the main menu.
2. **Enter branch name:** Provide an identifier (e.g., `test_target_1`).
3. **Select Control Channel:** Choose your communication channel (Telegram Bot API or VK Bot API).
4. **Enter Bot Token:** Input your bot's API token.
5. **Enter Main User ID:** Provide your personal account ID to assign primary administrator rights.
6. **Compilation & Upload:** The builder encrypts configuration data, compiles payloads for Linux (`Billy`) and Windows (`Billy.exe`) via `garble`, and uploads artifacts to storage.

---

## 3. Delete Branch

Removes an existing target build and purges remote assets.

1. Select **Delete Branch**.
2. Locate the target from the numbered branch list.
3. Enter the index of the branch to remove.
4. The builder permanently deletes remote binaries, session data, and logs from cloud storage, updating the master index.

---

## 4. Set Cloud Storage

Configures backend storage for builds, encrypted configurations, and runtime logs. Must be configured before generating branches.

1. Select **Set Cloud Storage** from the main menu.
2. Choose a storage backend:
   * `LocalStorage` — Local filesystem storage (for debugging).
   * `YandexDisk` — Remote Yandex Disk REST API storage (recommended).
3. Enter your **Cloud Storage Token**:
   * *Yandex Disk:* Provide an OAuth application token with REST API permissions.
4. The verified session token is cached locally in `.session`.