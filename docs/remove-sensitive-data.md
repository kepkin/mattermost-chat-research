# User Guide: Removing Personal & Sensitive Data

When exporting data from Mattermost, it's essential to remove any information that could identify users or leak internal company details. This guide explains how to use the `config.yaml` file to automate this process.

## 1. Automatic @Mention Removal

The tool is designed to identify and remove all `@usernames` from the message text automatically. You don't need to configure anything for this; it's a built-in privacy feature that helps prevent real usernames from appearing in your dataset.

## 2. Categorizing Assistants vs. Clients

In your exported data, user IDs are replaced with roles to hide individual identities. Users are categorized as either an **Assistant** or a **Client**.

### How to Configure Assistants

List the Mattermost usernames of all team members who should be labeled as "assistant" in the `assistant` section of your `config.yaml`:

```yaml
assistant:
  - login1
  - login2
  - login3
```

- **Assistant**: Any user whose username is in this list.
- **Client**: Every other user who had a message in the channel.

## 3. Custom Data Cleanup Patterns

To remove sensitive information like internal URLs, email addresses, or specific keywords (e.g., "Your Company", "Secret Project"), use the `data_cleanup_patterns` section.

Each pattern uses **Regular Expressions (Regex)** for powerful searching.

### Example Configuration

```yaml
data_cleanup_patterns:
  # Replace internal domain with a generic one
  - {pattern: "acme.com", replacement: "example.com"}
  
  # Replace company name mentions
  - {pattern: "Acme", replacement: "OurCompany"}

  # Mask email addresses
  - {pattern: "[a-zA-Z0-9._%+-]+@acme\\.com", replacement: "user@example.com"}
```

> [!TIP]
> Since the tool uses regular expressions, make sure to escape special characters like dots with a double backslash (e.g., `acme\\.com`).

## 4. Testing Your Configuration

Before you finalize your export, it's a good idea to see exactly what the tool is doing. Use the `--substitute false` flag to get a raw dump with the original user IDs and names. This allows you to verify if your regex patterns are covering all cases.

```bash
mm-toolbox get-posts some-channel --substitute false --from 2024-01-01
```

Once you are confident with your `config.yaml`, run the command without the flag (as it defaults to `true`) to generate your anonymized dataset.
