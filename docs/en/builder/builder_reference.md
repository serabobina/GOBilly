# CLI Builder Guide

The GOBilly Builder is an interactive command-line interface used to manage your cloud storage and compile RAT agents. This guide explains each core function available in the builder's main menu.

## 1. Get Branches

This function allows you to view all your currently configured builds (branches) stored in the cloud.

1. Select **Get Branches**.
2. The builder will fetch data from your cloud storage and display a list of all available branches.
3. For each branch, you will see its name, the remote cloud path where its files are stored, and the creation date.

## 2. Add Branch

A **"Branch"** in GOBilly represents a specific build configuration of your RAT. Each branch gets its own unique encryption keys, configuration, and compiled binary files.

1. Select **Add Branch** from the main menu.
2. **Enter branch name:** Give your build a recognizable name (e.g., `test_target_1`).
3. **Select Control Channel:** Choose the platform you want to use to control the agent (e.g., Telegram Bot API or VK Bot API).
4. **Enter Bot Token:** Provide the API token for your Telegram or VK bot.
5. **Enter Main User ID:** Provide your personal account ID for the selected platform (e.g., your Telegram ID). This sets you as the main administrator with full permissions.
6. **Compilation & Upload:** The builder will automatically encrypt your configuration, compile the agent for both Linux (`Billy`) and Windows (`Billy.exe`) using `garble`, and upload the final branch folder directly to your configured Cloud Storage.


## 3. Delete Branch

If you no longer need a specific build or want to clean up your cloud storage, use this function.

1. Select **Delete Branch**.
2. The builder will display a numbered list of all your active branches.
3. Enter the index number of the branch you want to delete.
4. The builder will permanently delete the compiled binaries, configurations, and logs associated with this branch from your Cloud Storage and remove it from the master configuration.

## 4. Set Cloud Storage

**Important:** You must configure your cloud storage before using any other functions. The builder uses this storage to host your configuration files, compiled agents, and logs.

1. Select **Set Cloud Storage** from the main menu.
2. The builder will prompt you to choose a storage provider. Currently supported:
   *   `LocalStorage` (primarily for local debugging)
   *   `YandexDisk` (Recommended for production)
3. Enter your **Cloud Storage Token**:
   *   *For Yandex Disk:* You need to generate an OAuth token for the Yandex Disk REST API. 
4. Once verified, the token is saved locally in a `.session` file. You won't need to enter it again unless you want to change the storage.