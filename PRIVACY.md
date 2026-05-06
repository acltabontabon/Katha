# Privacy Policy

Katha is designed to be **private by default**. We believe your work history and reflections belong to you.

## 1. No Data Collection
We do not collect, store, or transmit any of your personal data to our own servers.
- **No Analytics**: We do not use cookies, tracking pixels, or telemetry to monitor your usage.
- **No Crash Reporting**: Error logs stay on your machine.
- **No Account Required**: You do not need to create a Katha account to use the app.

## 2. What Data Katha Reads
Katha reads data from your GitHub and GitLab accounts to generate your narratives:
- **Activity Data**: Commit messages, Pull Request titles/descriptions, and Issue titles/descriptions.
- **Profile Info**: Your username and avatar URL (used for display within the app).
- **Code**: Katha does not "read" your entire codebase; it only fetches the metadata (commits/PRs) associated with your activity.

## 3. What Data Katha Stores
All data is stored locally on your device:
- **Generated Narratives**: Your "Kathas" are saved in a local SQLite database.
- **Activity Summaries**: Metadata about your activity is cached locally to speed up the app.
- **Credentials**: Your GitHub/GitLab tokens are stored securely.

## 4. AI and Third Parties
Katha uses **local AI** (via Ollama) to process your data.
- **No Cloud AI**: Your activity data and narratives are **never** sent to external AI providers like OpenAI or Google.
- **GitHub/GitLab**: Katha interacts with these services directly from your machine. These services will see the API requests made by Katha, subject to their own privacy policies.

## 5. How to Delete Your Data
You have full control over your data. To reset or delete your data:
1. **Tokens**: You can disconnect your GitHub/GitLab accounts in the app settings, which deletes the stored tokens.
2. **Local Data**: You can delete the Katha data directory to remove all generated narratives and settings:
   - **macOS**: `rm -rf ~/Library/Application\ Support/Katha`
   - **Linux**: `rm -rf ~/.config/Katha`
   - **Windows**: Delete `%AppData%\Katha`

## 6. Known Limitations
- **Local Logs**: Like most applications, Katha or its framework (Wails) may generate logs for debugging. While Katha avoids logging sensitive data, logs might contain non-sensitive metadata about API requests.
- **Unencrypted Database**: The local SQLite database (`katha.db`) is not encrypted by default. If your machine is shared, other users with access to your file system could potentially read it.

## 7. Changes to This Policy
As an open-source project, any changes to how Katha handles data will be reflected in the source code and this document.
