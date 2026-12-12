# act - AWS Connect TUI

A terminal UI for connecting to AWS resources via Session Manager — EC2 instances, ECS containers, and port forwarding.

No extra dependencies — just the AWS CLI and the Session Manager plugin.

![demo](https://github.com/brunodasilvalenga/act/raw/main/demo.gif)

**[View the landing page →](https://brunodasilvalenga.github.io/act/)**

## Features

- **EC2 Connect** — List running instances, filter, and start SSM sessions
- **ECS Exec** — Pick a cluster, service, and task to exec into a container
- **Port Forwarding** — Forward local ports to remote instances via SSM
- **Remote Host Forwarding** — Forward ports to remote hosts (e.g., RDS) through a bastion
- **RDS Forwarding** — Interactive RDS picker with bastion-based port forwarding
- **Managed AD** — List, inspect, and manage AWS Managed Microsoft AD users, groups, and memberships (create, disable, delete, reset passwords) with `act ad`, or interactively with `act ad select`
- **ECS Logs** — Auto-detect and tail CloudWatch logs from ECS services
- **RDP over SSM** — RDP to Windows instances via SSM port forwarding with auto-client launch
- **SSH over SSM** — SSH to instances without open inbound ports
- **File Copy over SSM** — Copy files to/from instances via `act ec2 cp` (scp over the same SSM tunnel)
- **Run Command** — Execute a command or script on an instance via SSM Run Command (no session needed)
- **Favorites** — Save and quickly connect to frequently used instances
- **Tag Filtering** — Filter EC2 instances by tags
- **Multi-Environment Config** — Switch between environments (prod, staging, etc.)
- **Config File** — Set defaults in `~/.act.json` (profile, region, favorites, environments)
- **Environment Variables** — Falls back to `AWS_PROFILE`, `AWS_REGION`, `AWS_DEFAULT_REGION`
- **Self-Upgrade** — Update to latest version with `act upgrade`
- **Doctor** — Verify dependencies and configuration with `act doctor`, or auto-fix missing tools with `act doctor --fix`
- **Cross-Platform** — Works on macOS, Linux, and Windows

## Prerequisites

- [AWS CLI v2](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html) installed and configured
- [Session Manager plugin](https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager-working-with-install-plugin.html) installed
- IAM permissions for `ec2:DescribeInstances`, `ec2:GetPasswordData`, `ssm:StartSession`, `ssm:SendCommand`, `ssm:GetCommandInvocation`, `ecs:ListClusters`, `ecs:ListTasks`, `ecs:DescribeTasks`, `ecs:ExecuteCommand`, `ecs:ListServices`, `ecs:DescribeServices`, `ecs:DescribeTaskDefinition`, `rds:DescribeDBInstances`, `logs:GetLogEvents`, `logs:FilterLogEvents`, `sts:GetCallerIdentity`, `ds:DescribeDirectories`, `ds:DescribeDirectoryDataAccess`, `ds:AccessDSData`, `ds-data:ListUsers`, `ds-data:DescribeUser`, `ds-data:ListGroups`, `ds-data:DescribeGroup`, `ds-data:ListGroupMembers`, `ds-data:ListGroupsForMember`, `ds-data:CreateUser`, `ds-data:DisableUser`, `ds-data:DeleteUser`, `ds-data:CreateGroup`, `ds-data:DeleteGroup`, `ds-data:AddGroupMember`, `ds-data:RemoveGroupMember`, `ds:ResetUserPassword`
- For `act ad`: an AWS Managed Microsoft AD directory with Directory Data access enabled (`aws ds enable-directory-data-access --directory-id d-xxxxxxxxxx`), and an AWS CLI v2 recent enough to include the `ds-data` commands
- EC2 instances must have the SSM Agent running and proper IAM role attached
- For `ec2 ssh`: OpenSSH client (`ssh`), and either an SSH key already configured on the target instance, or `--push-key` to add your local public key to the target's `authorized_keys` via SSM Run Command (only needs the SSM Agent — no extra on-instance agent; the key persists until removed, and `--push-key` prints the exact command to remove it; not supported for Windows targets — use `ec2 rdp` instead); for `ec2 cp`: OpenSSH client (`scp`) and an SSH key configured on the target instance. `act doctor` checks for `ssh`/`scp` on PATH and warns (does not fail) if either is missing.
- For `ec2 rdp`: An RDP client (macOS: Microsoft Remote Desktop or built-in; Windows: mstsc). `act doctor` does not currently check for an RDP client.

## Installation

### Homebrew (macOS)

```bash
brew install brunodasilvalenga/tap/act
```

### From source

```bash
go install github.com/brunodasilvalenga/act@latest
```

### Quick install (curl)

```bash
curl -sSfL https://raw.githubusercontent.com/brunodasilvalenga/act/main/install.sh | sh
```

### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/brunodasilvalenga/act/main/install.ps1 | iex
```

### From releases

Download the binary for your platform from the [Releases](https://github.com/brunodasilvalenga/act/releases) page.

## Usage

```
act [global flags] <command> [command flags]
```

### Commands

| Command | Description |
|---------|-------------|
| `ec2` | Connect to EC2 instance via SSM session |
| `ec2 ssh` | SSH to EC2 instance via SSM |
| `ec2 cp` | Copy a file to/from EC2 instance via SSM |
| `ec2 rdp` | RDP to Windows EC2 instance via SSM |
| `forward` | Port forwarding via SSM |
| `ecs` | Connect to ECS container via execute-command |
| `ecs logs` | Tail ECS service logs |
| `rds` | Port forward to RDS instance via SSM |
| `ad` | Manage AWS Managed Microsoft AD users and groups |
| `ssm run` | Run a command or script on an instance via SSM |
| `fav` | Connect to a favorite instance |
| `env` | Manage named environments |
| `init` | Create `~/.act.json` configuration file interactively |
| `doctor` | Check system dependencies and configuration |
| `upgrade` | Upgrade act to the latest version |

### Global Flags

| Flag | Description |
|------|-------------|
| `--profile` | AWS profile to use |
| `--region` | AWS region to use |
| `--env` | Environment name (from ~/.act.json environments) |
| `--version` | Show version information |

### Examples

```bash
# Connect to an EC2 instance (interactive picker)
act ec2

# Connect with a specific profile and region
act --profile production --region us-west-2 ec2

# Filter instances by tag
act ec2 --tag Environment=production
act ec2 --tag Name=bastion --tag Team=platform

# Use a named environment
act --env prod ec2

# Port forward local port 5432 to a selected instance
act forward --local-port 5432

# Port forward with explicit target
act forward --local-port 5432 --remote-port 5432 --target i-0123456789abcdef0

# Port forward to a remote host through a bastion
act forward --local-port 5432 --remote-port 5432 --remote-host mydb.internal.com --target i-bastion123

# Forward to an RDS instance (interactive picker)
act rds

# RDS with explicit bastion
act rds --bastion i-0123456789abcdef0

# RDS with custom local port
act rds --local-port 5433

# RDS direct connection (VPC endpoint, no bastion)
act rds --no-bastion

# AWS Managed Microsoft AD
act ad select                  # pick a directory once, then run actions from a menu
act ad user list
act ad user show jdoe
act ad user groups jdoe
act ad user create jdoe --given-name Jane --surname Doe --email jdoe@example.com
act ad user reset-password jdoe
echo "$NEW_PASSWORD" | act ad user reset-password jdoe --password-stdin
act ad user disable jdoe
act ad user delete jdoe --yes
act ad group list
act ad group show "Domain Admins"
act ad group members "Domain Admins" --directory d-1234567890
act ad group create Developers --scope Global --type Security
act ad group add-member Developers jdoe
act ad group remove-member Developers jdoe
act ad group delete Developers

# RDP to a Windows instance via SSM (auto-opens RDP client on macOS/Windows)
act ec2 rdp
act ec2 rdp --key ~/.ssh/my-key.pem                  # retrieves password (masked by default)
act ec2 rdp --key ~/.ssh/my-key.pem --show-password  # prints password in plaintext
act ec2 rdp --no-open --local-port 13389
act ec2 rdp --target i-0123456789abcdef0

# SSH to an instance via SSM (real SSH with ProxyCommand)
act ec2 ssh
act ec2 ssh --user ubuntu
act ec2 ssh --user ec2-user --target i-0123456789abcdef0
act ec2 ssh --push-key                                       # push your local pubkey via SSM Run Command first
act ec2 ssh --push-key --push-key-path ~/.ssh/my_key.pub     # push a specific key

# Copy a file to an instance via SSM (scp over the same SSH ProxyCommand)
act ec2 cp ./deploy.tar.gz /opt/app/deploy.tar.gz
act ec2 cp --user ubuntu --target i-0123456789abcdef0 ./config.yml /etc/app/config.yml

# Copy a file *from* an instance
act ec2 cp --download /var/log/app.log ./app.log

# Copy a directory recursively
act ec2 cp --recursive ./dist /opt/app/dist

# Tail ECS service logs (auto-detects log group)
act ecs logs

# Tail with explicit cluster and service
act ecs logs --cluster my-cluster --service my-service

# Tail with custom time range
act ecs logs --log-group /ecs/my-service --since 1h

# Run a command on an instance (interactive picker)
act ssm run --command "systemctl status nginx"

# Run multiple commands on a specific instance
act ssm run --target i-0123456789abcdef0 --command "df -h" --command "uptime"

# Run a local script
act ssm run --script ./deploy.sh --timeout 600

# Fire-and-forget (don't wait for completion)
act ssm run --no-wait --command "sudo reboot"

# Exec into an ECS container (interactive cluster/task picker)
act ecs

# Exec into a specific cluster, filtered by service
act ecs --cluster my-cluster --service my-service

# Favorites
act fav                              # picker + connect
act fav list                         # list favorites (non-interactive)
act fav add i-0123456789abcdef0      # add to favorites
act fav rm i-0123456789abcdef0       # remove from favorites

# Named environments
act env list                                            # list environments
act --profile production --region us-west-2 env add prod
act env rm prod
act env use prod                                        # set as default (used when --env is omitted)

# Create config file interactively
act init

# Check dependencies
act doctor

# Auto-fix missing dependencies (prompts before each install)
act doctor --fix

# Auto-fix without prompting (e.g. in a provisioning script)
act doctor --fix --skip-confirm

# Upgrade to latest version
act upgrade
```

### Managed AD notes

Objects can only be managed inside the directory's own OU. New users are disabled until a password is set, and `act ad user reset-password` re-enables a disabled account. There is no enable or unlock command because the AWS Directory Service Data API does not offer one. Passwords are prompted for (twice, no echo) or read from one line of stdin with `--password-stdin`; they are never accepted as a command-line value. `user disable`, `user delete` and `group delete` ask you to type the object name unless `--yes` is given, and refuse to run without a terminal unless `--yes` is passed.

### `ec2` vs `ec2 ssh`

| | `act ec2` | `act ec2 ssh` |
|---|---|---|
| Protocol | SSM session (shell) | SSH over SSM tunnel |
| SSH keys needed | No | Yes (key on instance) |
| SCP/rsync | No | Yes |
| Port forwarding | Use `act forward` | SSH -L/-R flags |
| Agent forwarding | No | Yes (-A) |

To use SCP/rsync directly (without `act`), add this to `~/.ssh/config`:

```
Host i-*
    User ec2-user
    StrictHostKeyChecking no
    UserKnownHostsFile /dev/null
    ProxyCommand aws ssm start-session --target %h --document-name AWS-StartSSHSession --parameters portNumber=%p
```

Then:
```bash
scp file.txt i-0123456789abcdef0:/tmp/
rsync -avz ./dir i-0123456789abcdef0:/opt/app/
```

### Controls

| Key | Action |
|-----|--------|
| Type | Filter instances |
| Up/Down | Navigate list |
| Enter | Connect to selected instance |
| Backspace | Clear search character |
| Esc / Ctrl+C | Quit |

## Configuration

Run `act init` to create `~/.act.json` interactively, or create it manually:

```json
{
  "default_profile": "production",
  "default_region": "ap-southeast-2",
  "default_environment": "prod",
  "favorites": ["i-0123456789abcdef0"],
  "environments": {
    "prod": {
      "profile": "production",
      "region": "ap-southeast-2"
    },
    "staging": {
      "profile": "staging",
      "region": "us-west-2"
    }
  }
}
```

`default_environment` is set via `act env use <name>` and marks which named
environment to use when `--env` is omitted.

Resolution order for profile/region:
1. CLI flag (`--profile`, `--region`)
2. Environment lookup (`--env` name in config)
3. Default environment (`default_environment` in config, set via `act env use`)
4. Environment variable (`AWS_PROFILE`, `AWS_REGION`, `AWS_DEFAULT_REGION`)
5. Config file defaults (`~/.act.json`)

## How it works

1. Runs AWS API calls to fetch running instances/clusters/tasks/RDS instances
2. Displays an interactive TUI for selection with real-time filtering
3. Executes the appropriate AWS CLI command (`ssm start-session`, port forwarding, `ecs execute-command`, or `logs tail`)

No custom SSH keys, no bastion hosts, no open inbound ports required.

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.

## License

MIT License - see [LICENSE](LICENSE) for details.
