# Mattermost Toolbox

A CLI tool for extracting threads from support channels, anonymizing them, and performing further analysis. It supports exporting data in `ndjson` format for processing in Label Studio.

## Getting Started

### Installation

Build the binary using Go:

```bash
go build -o mm-toolbox ./cmd/mm-toolbox
```

### Authentication (Personal Account)

The easiest way to authenticate is to use your browser's session. 

1. Open Mattermost in your browser.
2. Open Developer Tools (F12) and go to the **Network** tab.
3. Filter by `XHR` or `Fetch` and look for calls to the Mattermost API (e.g., `posts`, `channels`).
4. Right-click on a request and select **Copy > Copy as cURL**.
5. Save the copied command into a file (e.g., `curl.txt`).

![getting curl file](getting-curl-file.png)

Verify that the authentication works by running a simple search:

```bash
./mm-toolbox --curl-file ./curl.txt search "test" 
```

## Global Configuration

Usually curl file contains enough information to do all the requests, so you can also create an `.env` file 
```
CURL_FILE=.curl.txt
```

If your mattermost server has several teams configured (usually not the case), please add it's id to the .env file (or you can pass it using --team-id flag)
```
TEAM_ID=<team-id>
```

You can list all teams using `get-teams` command:

```bash
./mm-toolbox --curl-file curl.txt get-teams
```

Also see these important configuration options:
 - removing sensitive data like personal data or your site mentions [remove-sensitive-data.md](remove-sensitive-data.md)

## Common Commands

### 1. Get Posts from a Channel
Retrieve message history from a specific channel.

**Using a date range:**
```bash
./mm-toolbox get-posts community-team --from 2026-03-01 --to 2026-03-28 --out ndjson
```

**Using a Post ID or URL:**
Sometimes it's easier to fetch posts starting from a specific message. You can provide a Post ID or even the full URL of the post from your browser.

![getting post link](getting-post-link.png)

```bash
./mm-toolbox get-posts community-team --before-id https://community.mattermost.com/core/pl/utk4uwt9siyajbd78g9kuu97fw --from 2026-03-01 --out ndjson
```

**Options:**
- `--recursive` / `-r`: Include all thread replies in the output.
- `--out` / `-o`: Choose between `table` (for humans) and `ndjson` (for machines).

### 2. Search for Posts
Use Mattermost's native query syntax:
```bash
./mm-toolbox search 'in:support-chat from:user123 "issue resolved"'
```

### 3. Get a Specific Thread
Fetch a single thread given the channel and parent post ID:
```bash
./mm-toolbox get-thread --channel-id <id> --parent-post <id>
```

## Output Formats

### Table
The default format, optimized for readability in the terminal.

### NDJSON
A line-delimited JSON format suitable for piping into **Label Studio**.

Example workflow for Label Studio:
```bash
./mm-toolbox get-posts support --from 2026-01-01 --to 2026-03-28 --out ndjson > posts.jsonl
```
