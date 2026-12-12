package main

import (
	"fmt"
	"os"
)

func printUsage() {
	fmt.Fprintf(os.Stderr, `act - AWS Connect TUI

Usage: act [global flags] <command> [command flags]

Commands:
  ec2          Connect to EC2 instance via SSM session
  ec2 ssh      SSH to EC2 instance via SSM
  ec2 rdp      RDP to Windows EC2 instance via SSM
  forward      Port forwarding via SSM
  ecs          Connect to ECS container via execute-command
  ecs logs     Tail ECS service logs
  rds          Port forward to RDS instance via SSM
  ad           Manage AWS Managed Microsoft AD users and groups
  ssm run      Run a command or script on an instance via SSM
  fav          Connect to a favorite instance
  env          Manage named environments
  init         Create ~/.act.json configuration file
  doctor       Check system dependencies and configuration
  upgrade      Upgrade act to the latest version

Global Flags:
  --profile    AWS profile to use
  --region     AWS region to use
  --env        Environment name (from ~/.act.json environments)
  --version    Show version information

Run 'act <command> help' for command-specific help.
`)
}

func printEC2Help() {
	fmt.Fprintf(os.Stderr, `act ec2 - Connect to EC2 instance via SSM session

Usage: act [global flags] ec2 [subcommand|flags]

Launches an interactive instance picker and starts an SSM session
to the selected instance.

Subcommands:
  ssh          SSH to EC2 instance via SSM (see 'act ec2 ssh help')
  rdp          RDP to Windows EC2 instance via SSM (see 'act ec2 rdp help')
  cp           Copy a file to/from EC2 instance via SSM (see 'act ec2 cp help')

Flags:
  --tag        Filter instances by tag (key=value, can be repeated)

Global Flags:
  --profile    AWS profile to use
  --region     AWS region to use
  --env        Environment name
`)
}

func printForwardHelp() {
	fmt.Fprintf(os.Stderr, `act forward - Port forwarding via SSM

Usage: act [global flags] forward [flags]

Flags:
  --local-port    Local port for forwarding (required)
  --remote-port   Remote port for forwarding (defaults to local-port)
  --target        Target instance ID (skip instance picker)
  --remote-host   Remote host for forwarding (uses remote host document)
  --tag           Filter instances by tag (key=value, can be repeated)

Global Flags:
  --profile       AWS profile to use
  --region        AWS region to use
  --env           Environment name

Examples:
  act forward --local-port 5432
  act forward --local-port 5432 --remote-port 5432 --target i-0123456789abcdef0
  act forward --local-port 5432 --remote-port 5432 --remote-host mydb.internal.com --target i-bastion123
`)
}

func printECSHelp() {
	fmt.Fprintf(os.Stderr, `act ecs - Connect to ECS container via execute-command

Usage: act [global flags] ecs [subcommand|flags]

Subcommands:
  logs         Tail ECS service logs (see 'act ecs logs help')

Flags:
  --cluster    ECS cluster name (skip cluster picker)
  --service    Filter tasks by service name

Global Flags:
  --profile    AWS profile to use
  --region     AWS region to use
  --env        Environment name

Examples:
  act ecs
  act ecs --cluster my-cluster
  act ecs --cluster my-cluster --service my-service
`)
}

func printRDSHelp() {
	fmt.Fprintf(os.Stderr, `act rds - Port forward to RDS instance via SSM

Usage: act [global flags] rds [flags]

Forwards a local port to an RDS instance through an EC2 bastion via SSM.

Flags:
  --local-port   Local port (defaults to RDS instance port)
  --bastion      Bastion EC2 instance ID (skip picker)
  --no-bastion   Direct connection via VPC endpoint (no bastion needed)
  --tag          Filter bastion instances by tag (key=value, can be repeated)

Global Flags:
  --profile      AWS profile to use
  --region       AWS region to use
  --env          Environment name

Examples:
  act rds
  act rds --bastion i-0123456789abcdef0
  act rds --local-port 5433
  act rds --no-bastion
`)
}

func printADHelp() {
	fmt.Fprintf(os.Stderr, `act ad - Manage AWS Managed Microsoft AD users and groups

Usage: act [global flags] ad <select | user|group <subcommand> [name]> [flags]

Inspect and manage users, groups and membership through the AWS Directory
Service Data API (aws ds-data). Only AWS Managed Microsoft AD directories
are supported.

Subcommands:
  select                              Interactive session: pick a directory, then run actions from a menu
  user list                           List all users
  user show [name]                    Show user details (picker if name omitted)
  user groups [name]                  List groups the user belongs to
  user create <name>                  Create a user, then prompt for its password
  user reset-password [name]          Set a new password (also re-enables a disabled account)
  user disable [name]                 Disable a user
  user delete [name]                  Delete a user
  group list                          List all groups
  group show [name]                   Show group details (picker if name omitted)
  group members [name]                List members of a group
  group create <name>                 Create a group
  group delete [name]                 Delete a group
  group add-member <group> <member>   Add a user or group to a group
  group remove-member <group> <member>  Remove a member from a group

Flags:
  --directory       Directory ID (d-xxxxxxxxxx); skips directory discovery
  --given-name      user create: given name
  --surname         user create: surname
  --email           user create: email address
  --no-password     user create: do not set a password (the user stays disabled)
  --password-stdin  user create / reset-password: read the password from one line of stdin
  --scope           group create: DomainLocal, Global, Universal or BuiltinLocal
  --type            group create: Security or Distribution
  --yes             user disable/delete, group delete: skip the typed-name confirmation

Global Flags:
  --profile      AWS profile to use
  --region       AWS region to use
  --env          Environment name

Notes:
  - Passwords are prompted for (twice, no echo) and never accepted as a
    command-line value; use --password-stdin in scripts.
  - New users are disabled until a password is set. reset-password enables
    a disabled account. There is no enable or unlock command: the API has none.
  - Objects can only be managed inside the directory's own OU.
  - disable and delete ask you to type the object name unless --yes is given;
    without a terminal, --yes is required.

Prerequisite: Directory Data access must be enabled on the directory:
  aws ds enable-directory-data-access --directory-id d-xxxxxxxxxx

Examples:
  act ad select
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
`)
}

func printSSMHelp() {
	fmt.Fprintf(os.Stderr, `act ssm - Execute commands via SSM Run Command

Usage: act [global flags] ssm [subcommand|flags]

Subcommands:
  run          Run a command or script on an instance (see 'act ssm run help')

Global Flags:
  --profile    AWS profile to use
  --region     AWS region to use
  --env        Environment name
`)
}

func printSSMRunHelp() {
	fmt.Fprintf(os.Stderr, `act ssm run - Run a command or script on an EC2 instance via SSM

Usage: act [global flags] ssm run [flags]

Runs one or more shell commands (or a local script file) on a target
instance via AWS Systems Manager Run Command, waits for completion, and
prints stdout/stderr. Automatically uses AWS-RunPowerShellScript for
Windows instances and AWS-RunShellScript for everything else.

Flags:
  --target       Target instance ID (skip instance picker; Linux assumed, use the picker to target Windows instances)
  --command      Command to run (repeatable; each occurrence is one line)
  --script       Path to a local script file to run (mutually exclusive with --command)
  --timeout      Command timeout in seconds (default 300)
  --comment      Optional comment shown in the Systems Manager console
  --no-wait      Submit the command and exit without waiting for it to finish
  --tag          Filter instances by tag (key=value, can be repeated)

Global Flags:
  --profile      AWS profile to use
  --region       AWS region to use
  --env          Environment name

Examples:
  act ssm run --command "systemctl status nginx"
  act ssm run --target i-0123456789abcdef0 --command "df -h" --command "uptime"
  act ssm run --script ./deploy.sh --timeout 600
  act ssm run --no-wait --command "sudo reboot"
`)
}

func printECSLogsHelp() {
	fmt.Fprintf(os.Stderr, `act ecs logs - Tail ECS service logs

Usage: act [global flags] ecs logs [flags]

Auto-detects the CloudWatch log group from the ECS task definition
and tails the logs.

Flags:
  --cluster      ECS cluster name (skip cluster picker)
  --service      ECS service name (skip service picker)
  --log-group    Override auto-detected log group
  --since        How far back to start (default "5m")
  --no-follow    Disable follow mode (default: follows)

Global Flags:
  --profile      AWS profile to use
  --region       AWS region to use
  --env          Environment name

Examples:
  act ecs logs
  act ecs logs --cluster my-cluster --service my-service
  act ecs logs --log-group /ecs/my-service --since 1h
`)
}

func printEC2SSHHelp() {
	fmt.Fprintf(os.Stderr, `act ec2 ssh - SSH to EC2 instance via SSM

Usage: act [global flags] ec2 ssh [flags]

Starts a real SSH session using SSM as a ProxyCommand. This enables
SCP, rsync, agent forwarding (-A), and port forwarding (-L/-R).

Requires an SSH key configured on the target instance, or use --push-key
to add your local public key to the target's authorized_keys via SSM
Run Command first.

Flags:
  --target        Target instance ID (skip instance picker)
  --user          SSH user (default: prompt interactively)
  --tag           Filter instances by tag (key=value, can be repeated)
  --push-key      Add local SSH public key to the target's authorized_keys
                  via SSM Run Command before connecting (persists until
                  removed; prints the command to remove it)
  --push-key-path Path to public key to push (default: ~/.ssh/id_ed25519.pub
                  or ~/.ssh/id_rsa.pub)

Global Flags:
  --profile    AWS profile to use
  --region     AWS region to use
  --env        Environment name

Examples:
  act ec2 ssh
  act ec2 ssh --user ubuntu
  act ec2 ssh --user ec2-user --target i-0123456789abcdef0
  act ec2 ssh --push-key
  act ec2 ssh --push-key --push-key-path ~/.ssh/my_key.pub
`)
}

func printEC2CPHelp() {
	fmt.Fprintf(os.Stderr, `act ec2 cp - Copy a file or directory to/from an EC2 instance via SSM

Usage: act [global flags] ec2 cp [flags] <source> <destination>

Copies a file (or, with --recursive, a directory) between the local
machine and an EC2 instance using scp over an SSM-proxied SSH tunnel —
the same mechanism 'act ec2 ssh' uses. By default source is a local path
and destination is a remote path (upload); use --download to reverse the
direction.

Requires an SSH key configured on the target instance (same requirement
as 'act ec2 ssh').

Flags:
  --target      Target instance ID (skip instance picker)
  --user        SSH user (default: prompt interactively)
  --download    Copy from the instance to local instead of local to instance
  --recursive   Copy directories recursively
  --tag         Filter instances by tag (key=value, can be repeated)

Global Flags:
  --profile     AWS profile to use
  --region      AWS region to use
  --env         Environment name

Examples:
  act ec2 cp ./deploy.tar.gz /opt/app/deploy.tar.gz
  act ec2 cp --user ubuntu ./deploy.tar.gz /home/ubuntu/deploy.tar.gz
  act ec2 cp --target i-0123456789abcdef0 ./config.yml /etc/app/config.yml
  act ec2 cp --download /var/log/app.log ./app.log
  act ec2 cp --recursive ./dist /opt/app/dist
`)
}

func printFavHelp() {
	fmt.Fprintf(os.Stderr, `act fav - Manage and connect to favorite instances

Usage: act [global flags] fav [subcommand]

Subcommands:
  (none)       Show favorites picker and connect
  list         List favorites (non-interactive)
  add <id>     Add instance to favorites
  rm <id>      Remove instance from favorites

Global Flags:
  --profile    AWS profile to use
  --region     AWS region to use
  --env        Environment name

Examples:
  act fav
  act fav list
  act fav add i-0123456789abcdef0
  act fav rm i-0123456789abcdef0
`)
}

func printDoctorHelp() {
	fmt.Fprintf(os.Stderr, `act doctor - Check system dependencies and configuration

Usage: act [global flags] doctor [--fix] [--skip-confirm]

Checks that all required tools are installed, credentials are valid,
and configuration is correct.

Flags:
  --fix            Attempt to automatically fix failing checks (currently:
                    installing a missing AWS CLI or Session Manager plugin).
                    Prompts for confirmation before each install unless
                    --skip-confirm is also given. Writes a log of every fix
                    attempt to ~/.act-doctor-fix.log.
  --skip-confirm   With --fix, run every available fix without prompting.
                    Has no effect without --fix.

Global Flags:
  --profile    AWS profile to use
  --region     AWS region to use
  --env        Environment name

Examples:
  act doctor
  act doctor --fix
  act doctor --fix --skip-confirm
`)
}

func printInitHelp() {
	fmt.Fprintf(os.Stderr, `act init - Create ~/.act.json configuration file

Usage: act init

Interactively creates a configuration file at ~/.act.json with
default AWS profile and region settings.

If the file already exists, shows current values and asks to overwrite.
`)
}

func printEC2RDPHelp() {
	fmt.Fprintf(os.Stderr, `act ec2 rdp - RDP to Windows EC2 instance via SSM

Usage: act [global flags] ec2 rdp [flags]

Starts a port forwarding session to port 3389 on a Windows EC2 instance
and optionally opens your RDP client.

Only Windows instances are shown in the picker.

Flags:
  --target       Target instance ID (skip instance picker)
  --local-port   Local port (default: 3389)
  --key          Path to private key for password decryption
  --show-password  Print the decrypted password in plaintext (default: masked)
  --no-open      Don't auto-open RDP client
  --tag          Filter instances by tag (key=value, can be repeated)

Global Flags:
  --profile      AWS profile to use
  --region       AWS region to use
  --env          Environment name

Examples:
  act ec2 rdp
  act ec2 rdp --key ~/.ssh/my-key.pem
  act ec2 rdp --no-open --local-port 13389
  act ec2 rdp --target i-0123456789abcdef0
`)
}

func printEnvHelp() {
	fmt.Fprintf(os.Stderr, `act env - Manage named environments (profile + region presets)

Usage: act env [subcommand]

Subcommands:
  list                                       List configured environments
  add <name>                                 Add or update an environment (use global --profile/--region flags)
  rm <name>                                  Remove an environment
  use <name>                                 Set an environment as the default (used when --env is omitted)

Examples:
  act env list
  act --profile production --region us-west-2 env add prod
  act env rm prod
  act env use prod
`)
}
