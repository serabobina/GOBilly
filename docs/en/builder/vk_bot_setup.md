# How to Create and Configure a VKontakte Bot

This guide walks through creating a VKontakte community, enabling API access, configuring the Long Poll service, and extracting credentials for GOBilly.

---

## Step 1: Create a VK Community

Bots operate under community permissions rather than personal profiles.

1. Navigate to [VK Communities](https://vk.com/groups).
2. Click **Create community**.
3. Select **Public page** or **Group**, fill in the basic details, and confirm creation.

<p align="center">
    <img src="../../../assets/guide/vk_bot_setup/vk_step1_create_group1.png" alt="Community creation page" width="32%" style="max-width: 48%; height: auto;">
  <img src="../../../assets/guide/vk_bot_setup/vk_step1_create_group2.png" alt="Community creation page: Step 2" width="32%" style="max-width: 48%; height: auto;">
  <img src="../../../assets/guide/vk_bot_setup/vk_step1_create_group3.png" alt="Community creation page: Step 3" width="32%" style="max-width: 48%; height: auto;">
  <br>
  <em>Creating a new VKontakte community.</em>
</p>

---

## Step 2: Enable Community Messages

1. Go to your community and click **Manage** in the right-hand panel.
2. Open the **Messages** tab.
3. Change message status to **Enabled** and save.

---

## Step 3: Generate API Access Token

1. Under the management menu, go to **API use** (or *API access*).
2. Click **Create token**.
3. Enable the **Messages** permission (access to community messages).
4. Generate the token, complete the verification prompt, and store the token securely.

---

## Step 4: Configure Long Poll API

GOBilly uses the Long Poll API to receive incoming events without requiring a public static IP or webhook endpoints.

1. In the **API use** section, switch to the **Long Poll API** tab.
2. Select the latest stable **API version** (`5.x` or higher).
3. Enable **Bot capabilities** and grant event subscriptions for incoming messages.

<p align="center">
<img src="../../../assets/guide/vk_bot_setup/vk_step4_longpoll.png" alt="Longpoll settings page">
<br>
<em>Configuring Long Poll API version and enabling bot events.</em>
</p>

---

## Step 5: Obtain Your Numerical User ID

Your numeric ID is required to register administrator access inside the builder.

1. Open your personal VK profile page.
2. Check your browser address bar. If you use a custom slug (`vk.com/username`), click any photo or wall post to reveal your numeric ID from the URL parameter (e.g., `vk.com/wall123456789_1` → user ID is `123456789`).
3. Alternatively, query an ID lookup bot inside VK.

---

## Summary

You now have the required parameters for builder configuration:
* **Community Access Token** (Step 3)
* **Numeric User ID** (Step 5)

Use both when creating a branch in the builder: select **VK Bot API** as the control channel, paste the community token, and enter your numeric ID as the Main User ID.
