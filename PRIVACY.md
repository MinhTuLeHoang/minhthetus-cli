# Privacy Policy for minhthetus-cli

**Effective Date:** December 13, 2026

`minhthetus-cli` ("the Software") is an open-source command-line interface tool developed and maintained by MinhTuLeHoang. This Privacy Policy explains how the Software handles your information.

## 1. Data Collection and Telemetry

`minhthetus-cli` does **not** collect, track, or transmit any usage analytics, telemetry, crash reports, or personal data to the developer or any third-party servers.

## 2. Locally Stored Data

To provide its features, `minhthetus-cli` stores configuration and metadata **strictly locally** on your device inside the `~/.minhthetus-cli/` directory:

- **Git Account Profiles (`git-accounts.json`):** Git account names, email addresses, and profile labels that you explicitly configure for switching Git identities.
- **Repository Metadata (`list-repo.json`):** Local filesystem paths and metadata of Git repositories you choose to track.
- **Command Aliases (`aliases.json`):** Custom CLI aliases and shortcuts you define.

This data never leaves your machine unless you explicitly invoke external commands (such as `git` operations or interacting with remote Git hosting providers like GitHub or GitLab through their respective CLI tools).

## 3. Network Requests

`minhthetus-cli` only makes network requests when you explicitly run commands that require external connectivity (for example, checking for new releases on GitHub or executing remote Git/repository actions). No background network calls are performed.

## 4. Data Control and Deletion

You have full control over all locally stored data. You can view, modify, or permanently delete all stored configuration and metadata at any time by removing the `~/.minhthetus-cli/` directory or individual JSON files within it.

## 5. Contact

If you have any questions about this Privacy Policy, please open an issue on the [GitHub repository](https://github.com/MinhTuLeHoang/minhthetus-cli/issues).
