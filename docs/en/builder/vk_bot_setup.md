# How to Create and Configure a VKontakte Bot

This guide covers the step-by-step process of creating a VKontakte community (group), configuring the necessary permissions, enabling Long Polling API, and obtaining the access token required for the GOBilly framework.

---

## Step 1: Create a VK Community

To build a bot in VK, you first need to create a public page or a group, as bots operate on behalf of communities rather than personal user accounts.

1. Go to [VKontakte Communities](https://vk.com/groups) (or your communities tab).
2. Click the **Create community** (or "Create group") button.
3. Choose an appropriate type (e.g., **Public page** or **Group**), fill in the name, category, and accept the terms.
4. Click **Create community**.

> ![Placeholder: Community Creation Page](assets/guide/vk_bot_setup/vk_step1_create_group.png)
> ![Placeholder: Community Creation Page](assets/guide/vk_bot_setup/vk_step1_create_group2.png)
> *Caption: Creating a new community in VK.*

---

## Step 2: Enable Community Messages

For a bot to receive and send commands, the messaging feature must be enabled in your community settings.

1. On your community's main page, click **Manage** (Settings) in the right-hand menu.
2. Go to the **Messages** section in the settings panel.
3. Set the Messages status to **Enabled**.
4. Save the changes.

<!-- >> ![Placeholder: Enabling Messages Settings](assets/guide/vk_bot_setup/vk_step2_enable_messages.png) -->
<!-- > *Caption: Enabling community messages in the management settings.* -->

---

## Step 3: Configure API and Generate Access Token

Next, you need to grant the application access to manage messages and generate a secret token.

1. In the community management menu, navigate to **API use** (or *API access*).
2. Click **Create token** (or *Generate token*).
3. Check the box for **Messages** (access to community messages) and any other required permissions.
4. Click **Generate** and confirm the security check if prompted.
5. Copy your generated **Access Token** and keep it secure. Do not share this token publicly.

<!-- > ![Placeholder: API Access and Token Generation](assets/guide/vk_bot_setup/vk_step3_api_token.png) -->
<!-- > *Caption: Generating the API token with Messages permissions.*-->

---

## Step 4: Configure Long Poll API

GOBilly uses the Long Polling API to receive updates from VK without needing an open public IP or webhook server.

1. In the same **API use** section, click on the **Long Poll API** tab.
2. Set the **API version** to the latest stable version (e.g., `5.x` or higher as supported by the application).
3. Ensure that **Bot capabilities** (Incoming messages) are explicitly enabled.

> ![Placeholder: Long Poll API Settings](assets/guide/vk_bot_setup/vk_step4_longpoll.png)
> *Caption: Configuring Long Poll API version and enabling bot events.* 

---

## Step 5: Obtain Your Numerical User ID

To configure the administrator permissions inside the framework, you will need your personal numerical VK User ID.

1. Go to your personal VK profile page.
2. Look at the URL in your browser address bar. If your profile uses a custom alias (e.g., `vk.com/id_name`), open any photo or post on your page to see the numerical ID in the link (e.g., `vk.com/wall123456789_1` — here `123456789` is your user ID).
3. Alternatively, you can use specialized ID-checker bots inside VK.

---

## Summary

You now have everything needed to integrate VK with GOBilly:
*   **Community Access Token** (from Step 3)
*   **Your Personal Numerical User ID** (from Step 5)

You can pass these credentials into the builder when adding a new branch.
