# CallKeeper

Telegram control and monitoring for Asterisk PJSIP. Linux, systemd, Go 1.22+. No external Go dependencies, Python, SQLite or CGO required at runtime.

## Deployment

Use **main** for production and **develop** for development. Builds take place on the VPS; no GitHub Actions artifact or release is required.

Prerequisites: Ubuntu 24.04 (or compatible Linux), an existing Asterisk PJSIP installation, a Telegram bot token, authorized Telegram user/chat IDs, and Git access to this repository. For a private repository, configure Git authentication on the VPS first (for example, a read-only SSH deploy key). Never put credentials in the clone URL.

As root:

```bash
apt update
apt install -y git golang-go vim
mkdir -p /apps
git clone -b main https://github.com/ttanga/CallKeeper.git /apps/callkeeper
cd /apps/callkeeper
bash install.sh
callkeeper edit
callkeeper check
callkeeper enable
callkeeper start
callkeeper status
```

Use the SSH clone URL instead if using a deploy key. The installer requires the existing asterisk system user, runs tests and vet, builds the executable, installs systemd units and the management command. It does not create or replace the existing PBX dialplan or SIP accounts. See [DEPLOY.md](DEPLOY.md) for PBX preflight and functional checks.

## Configuration

Edit **/apps/callkeeper/config.json** using `callkeeper edit` (Vim by default). On first installation this file is copied from [config.example.json](config.example.json). Existing configuration is preserved on updates.

| Setting | Meaning |
| --- | --- |
| bot_token | Telegram bot token from BotFather |
| chat_id | Numeric ID of the authorized private chat |
| user_ids | Array of authorized numeric Telegram user IDs |
| poll_seconds | PBX polling interval, seconds (default 3) |
| down_delay | Outage notification delay, seconds (default 60) |
| monitor_enabled | Initial monitoring switch; false in the example |
| default_target | Existing SIP ID used as the default inbound target; must have target=true |
| phones | Map of existing numeric SIP IDs to name and target (whether eligible for inbound routing) |
| provision_enabled | Optional SIP account creation; keep false until separate PBX setup is verified |
| sip_host | SIP hostname supplied to newly provisioned clients |
| sip_port | SIP TLS port supplied to clients (default 35061) |
| password_message_ttl | Credential message deletion delay in seconds (default 60) |

Replace the placeholder token and IDs, adapt the phone list to the existing PBX, and set the real SIP host if using provisioning. Both chat ID and user ID must be authorized. Do not commit config.json or credentials.

After changing configuration:

```bash
callkeeper check && callkeeper restart
callkeeper status
```

Bot settings stored in state may override monitor_enabled and down_delay. Use the bot settings to change those runtime overrides. Send /start in the authorized private chat and verify route switching, echo and monitoring. Do not run two consumers or a webhook for the same bot token.

## Update an existing installation

Back up config.json and state/ securely first. If provisioning is enabled, also back up the managed Asterisk configuration and stop the provisioning socket before updating (ensure no provisioning request is in progress).

For an existing checkout on develop, switch to main once:

```bash
cd /apps/callkeeper
git status --short
git fetch origin
git switch main
git pull --ff-only origin main
```

Resolve any local tracked changes before switching; do not reset or delete configuration or state. If main does not exist locally, use `git switch --track origin/main` instead.

Routine updates as root:

```bash
callkeeper update
callkeeper status
callkeeper logs
```

The update command pulls the current branch with --ff-only and runs install.sh. The installer tests and builds before stopping the active service, then restarts it and checks that it remains active. If provisioning was enabled, start its socket again after the update. No automatic deployment occurs on GitHub pushes.

## Management commands

| Command | Purpose |
| --- | --- |
| callkeeper start / stop / restart | Manage the service |
| callkeeper enable / disable | Enable or disable startup at boot |
| callkeeper status | systemd status |
| callkeeper logs / follow | Recent logs / live journal |
| callkeeper edit | Edit config.json |
| callkeeper check | Validate configuration and stored state |
| callkeeper test | Run Go tests |
| callkeeper version | Show Go binary build metadata |
| callkeeper update | Pull and install the checked-out branch |

## Storage and monitoring

- /apps/callkeeper/config.json: operator configuration (root:asterisk, 0640).
- /apps/callkeeper/state/state.json: runtime settings, devices, outage history, Telegram polling offset and persistent notification/deletion queues (0600).
- /apps/callkeeper/callkeeper-bin: installed executable.
- /etc/systemd/system/callkeeper.service: systemd unit; runs as asterisk.
- /usr/local/bin/callkeeper: management script.
- Asterisk AstDB gateway/target: selected inbound target.

Keep secure backups of configuration and state; stop the service for a consistent backup. History is limited to 1000 entries. Notification delivery is FIFO with retry; duplicates are possible after ambiguous network failures or crashes. Recovery notifications and history show durations such as 35 сек., 2 мин. 5 сек., or 1 ч. 2 мин. 5 сек. OPTIONS reachability is not proof that a cellular call succeeds.

## Optional SIP provisioning

See [PROVISION.md](PROVISION.md). Keep provision_enabled false until the dynamic dialplan, managed PJSIP include, TLS transport and socket are configured and verified. The helper runs as asterisk, not root. Telegram credential messages use protect_content and best-effort deletion; Telegram is not end-to-end encrypted. Passwords remain in the managed Asterisk configuration.

## Development

Work on develop. Before promoting to main, run:

```bash
go test -race ./...
go vet ./...
CGO_ENABLED=0 go build -o callkeeper-bin .
bash -n install.sh manage.sh
```

There is no GitHub Actions workflow. Live Asterisk and Telegram integration must be verified on the target server.
