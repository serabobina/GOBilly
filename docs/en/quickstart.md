# Quickstart Guide

This guide will walk you through the fastest way to get your first GOBilly agent compiled, deployed, and communicating with your bot. Assuming you have already followed the [Installation Guide](installation.md) and have the builder running[cite: 2].

## Step 1: Configure Cloud Storage

Before compiling an agent, the builder needs a place to store configurations, logs, and compiled binaries[cite: 2]. 

Launch the builder (`go run cmd/builder/main.go`) and select **4) Set Cloud Storage**. You will be prompted to choose a provider[cite: 2]:

*   **For Yandex Disk (Recommended):**
    You need to generate an OAuth token for the Yandex Disk REST API[cite: 2]. 
    *Guide: [How to get a Yandex OAuth token](https://oauth.yandex.com/client/new)*[cite: 2]
*   **For LocalStorage (Debugging only):**
    This saves files directly to a local `billy_storage/` folder on your machine. Useful for testing the builder without connecting to the cloud[cite: 2].

Enter your token when prompted. The builder will verify it and save it to a local `.session` file[cite: 2].

## Step 2: Prepare Your Bot

You need a bot to act as your Control Channel and your own User ID to become the main administrator. Choose your preferred platform[cite: 2]:

*   **For Telegram:**
    1. Go to [@BotFather](https://t.me/BotFather) in Telegram, create a new bot, and save the **Bot Token**[cite: 2].
    2. Find out your personal **Telegram User ID** (you can use bots like `@userinfobot`). Save this number[cite: 2].
*   **For VKontakte (VK):**
    1. Create a VK Community (Group)[cite: 2].
    2. In the group settings (Manage -> API usage -> Access tokens), generate a **Token** with "Messages" permissions. Ensure Bot capabilities (Messages) are enabled in the group settings[cite: 2].
    *Guide: [Getting a VK API access token](https://dev.vk.com/en/api/access-token/getting-started)*[cite: 2]
    3. Find out your personal **VK User ID** (it must be your numerical ID, e.g., `123456789`)[cite: 2].

## Step 3: Build Your First Agent (Add Branch)

A "Branch" is a specific build of your RAT with its own unique configuration and encryption keys[cite: 2].

1. In the builder's main menu, select **2) Add branch**[cite: 2].
2. **Enter branch name:** Type a name for your target (unique, e.g., `test_machine_01`)[cite: 2].
3. **Index of control channel:** Select the platform you prepared in Step 2 (e.g., `Telegram Bot API` or `VK Bot API`)[cite: 2].
4. **Enter token:** Paste your Bot Token[cite: 2].
5. **Enter your user ID:** Paste your personal User ID[cite: 2].
6. The builder will automatically obfuscate, compile the agent for both Windows (`Billy.exe`) and Linux (`Billy`), and upload the final folder directly to your Cloud Storage[cite: 2].

## Step 4: Deploy the Agent

Once the build is complete, you will obtain the compiled executables (`Billy.exe` for Windows, `Billy` for Linux).

1. **Retrieve the Agent:** You can grab the compiled binaries locally from the builder's output directory, or download them from your configured Cloud Storage (inside `billy_storage/branches/<branch_hash>/bin/`).
   *(Note: BadUSB deployment scripts and direct local payload generation are coming soon!)*
2. **Execution:** Transfer the executable or deploy your payload to the authorized test machine and run it. 

*Note: The agent runs silently. Upon execution, it will automatically hide itself, establish persistence, and initiate background guard processes*[cite: 2].

## Step 5: Verify Connection

1. Open Telegram or VK and navigate to the bot you configured in Step 2[cite: 2].
2. Send the command `/start`[cite: 2].
3. If everything was set up correctly, your bot will reply with a menu and a message confirming: **"RAT is active!"**[cite: 2]

Congratulations! Your GOBilly framework is successfully deployed. Check out the [Modules Reference](modules_reference.md) to learn how to manage the system, capture screens, use the shell, and assign roles to other users[cite: 2].