# Installation

This guide covers the prerequisites and steps required to download and run the GOBilly framework.

## 1. Prerequisites

Before you begin, ensure you have the following installed on your system:
*   **Git**: To clone the repository.
*   **Go**: Version 1.26.1 or higher is required.

## 2. Clone the Repository

Download the project directly from GitHub using your terminal or command prompt:

```bash
git clone https://github.com/serabobina/GOBilly.git
cd GOBilly
```

## 3. Install Garble (Obfuscator)

GOBilly relies on `garble` to obfuscate the agent's source code during compilation. You need to install it and ensure it's accessible via your system's `PATH`.

First, install the tool via Go:

```bash
go install mvdan.cc/garble@latest
```

Next, add the Go binary path to your system's environment variables based on your Operating System.

### For Linux Users
You need to add the Go `bin` directory to your shell configuration file (e.g., `.bashrc` or `.zshrc`) so the terminal can find the `garble` command.

1. Open your terminal.
2. Run the following command to append the path to your `.bashrc`:

   ```bash
   echo 'export PATH=$PATH:$(go env GOPATH)/bin' >> ~/.bashrc
   ```

3. Apply the changes:

   ```bash
   source ~/.bashrc
   ```
4. Check garble:
   ```bash
   garble version
   ```
   Exemplary output:
   ```bash
   mvdan.cc/garble v0.16.0
   ...
   ```

### For Windows Users
You need to add the Go `bin` directory to your System PATH.

1. Open the **Start Menu**, search for **Environment Variables**, and select **Edit the system environment variables**.
2. Click the **Environment Variables...** button.
3. Under **User variables**, find and select the `Path` variable, then click **Edit...**.
4. Click **New** and add the following path:

   ```text
   %USERPROFILE%\go\bin
   ```

5. Click **OK** on all windows to save. Restart your terminal (PowerShell or CMD) to apply the changes.
6. Check garble:
   ```bash
   garble version
   ```
   Exemplary output:
   ```bash
   mvdan.cc/garble v0.16.0
   ...
   ```

## 4. Run the Builder

Once `garble` is installed and recognized by your system, you are ready to start the GOBilly Builder. The Builder is an interactive CLI tool used to configure cloud storage, generate bot tokens, and compile your agents.

To launch the builder, run from the project root:

```bash
go run ./cmd/builder
```

The builder also supports a non-interactive command mode for scripting. See [CLI Builder Guide](builder/builder_reference.md) for the available commands (`branch get`, `branch add`, `branch delete`, `storage set`).

**See [Quick start](quickstart.md).**
