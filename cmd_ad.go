package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/brunodasilvalenga/act/internal/aws"
	"github.com/brunodasilvalenga/act/internal/tui"
)

// errADCancelled reports that the user backed out of a picker. One-shot
// commands exit 0 on it; the interactive session returns to the menu.
var errADCancelled = errors.New("cancelled")

// adContext carries what every ad action needs.
type adContext struct {
	directoryID string
	profile     string
	region      string
	interactive bool // true inside `act ad select`
}

// adAction is one `act ad <kind> <verb>` operation. The same table drives
// the one-shot dispatch in runAD and the menu in `act ad select`.
type adAction struct {
	kind  string // "user" or "group"
	verb  string // "list", "show", ...
	label string // menu label in `act ad select`
	run   func(c adContext, args []string) error
}

var adActions = []adAction{
	{"user", "list", "Users: list", adUserList},
	{"user", "show", "Users: show details", adUserShow},
	{"user", "groups", "Users: groups of a user", adUserGroups},
	{"user", "create", "Users: create", adUserCreate},
	{"user", "reset-password", "Users: reset password", adUserResetPassword},
	{"user", "disable", "Users: disable", adUserDisable},
	{"user", "delete", "Users: delete", adUserDelete},
	{"group", "list", "Groups: list", adGroupList},
	{"group", "show", "Groups: show details", adGroupShow},
	{"group", "members", "Groups: members", adGroupMembers},
	{"group", "create", "Groups: create", adGroupCreate},
	{"group", "delete", "Groups: delete", adGroupDelete},
	{"group", "add-member", "Groups: add member", adGroupAddMember},
	{"group", "remove-member", "Groups: remove member", adGroupRemoveMember},
}

const (
	adMenuSwitchDirectory = "Switch directory"
	adMenuQuit            = "Quit"
)

// exitOnADError is the one-shot error policy: nil continues, a cancelled
// picker exits 0, anything else prints "Error: <err>" and exits 1.
func exitOnADError(err error) {
	if err == nil {
		return
	}
	if errors.Is(err, errADCancelled) {
		os.Exit(0)
	}
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}

// findADAction returns the action for `act ad <kind> <verb>`.
func findADAction(kind, verb string) (adAction, bool) {
	for _, a := range adActions {
		if a.kind == kind && a.verb == verb {
			return a, true
		}
	}
	return adAction{}, false
}

// findADActionByLabel returns the action shown with the given menu label.
func findADActionByLabel(label string) (adAction, bool) {
	for _, a := range adActions {
		if a.label == label {
			return a, true
		}
	}
	return adAction{}, false
}

// adMenuItems returns the menu rows: one per action, then the fixed items.
func adMenuItems(actions []adAction) []string {
	items := make([]string, 0, len(actions)+2)
	for _, a := range actions {
		items = append(items, a.label)
	}
	return append(items, adMenuSwitchDirectory, adMenuQuit)
}

// waitForEnter prints a prompt to out and blocks until a line is read
// from in (or in reaches EOF).
func waitForEnter(in io.Reader, out io.Writer) {
	fmt.Fprint(out, "\nPress Enter to return to the menu...")
	_, _ = bufio.NewReader(in).ReadString('\n')
}

// firstArg returns args[0], or "" when args is empty.
func firstArg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

func runAD(profile, region string, subArgs []string) {
	subArgs, directoryFlag := parseDirectory(subArgs)

	if len(subArgs) == 0 {
		printADHelp()
		os.Exit(0)
	}

	if subArgs[0] == "select" {
		if len(subArgs) > 1 {
			fmt.Fprintf(os.Stderr, "Unknown ad subcommand. Run 'act ad help' for usage.\n")
			os.Exit(1)
		}
		runADSession(profile, region, directoryFlag)
		return
	}

	// Validate the subcommand before making any AWS call.
	if len(subArgs) < 2 {
		fmt.Fprintf(os.Stderr, "Unknown ad subcommand. Run 'act ad help' for usage.\n")
		os.Exit(1)
	}
	action, ok := findADAction(subArgs[0], subArgs[1])
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown ad subcommand. Run 'act ad help' for usage.\n")
		os.Exit(1)
	}

	c := adContext{
		directoryID: resolveDirectory(profile, region, directoryFlag),
		profile:     profile,
		region:      region,
	}
	exitOnADError(action.run(c, subArgs[2:]))
}

// runADSession is `act ad select`: pick a directory once, then loop over
// an action menu until the user quits.
func runADSession(profile, region, directoryFlag string) {
	directoryID, err := selectDirectory(profile, region, directoryFlag)
	exitOnADError(err)

	for {
		picked, err := tui.RunPicker("Active Directory "+directoryID+" - select an action", adMenuItems(adActions))
		exitOnADError(err)
		if picked == "" || picked == adMenuQuit {
			return
		}

		if picked == adMenuSwitchDirectory {
			id, err := selectDirectory(profile, region, "")
			if errors.Is(err, errADCancelled) {
				continue
			}
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				waitForEnter(os.Stdin, os.Stderr)
				continue
			}
			directoryID = id
			continue
		}

		action, ok := findADActionByLabel(picked)
		if !ok {
			continue
		}
		c := adContext{directoryID: directoryID, profile: profile, region: region, interactive: true}
		err = action.run(c, nil)
		if errors.Is(err, errADCancelled) {
			continue
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		waitForEnter(os.Stdin, os.Stderr)
	}
}

// resolveDirectory returns the Managed AD directory ID to operate on: the
// --directory flag if given, otherwise the only Managed AD directory or a
// picker choice. It exits the process if no directory can be selected or if
// Directory Data access is not enabled for the directory.
func resolveDirectory(profile, region, directoryFlag string) string {
	id, err := selectDirectory(profile, region, directoryFlag)
	exitOnADError(err)
	return id
}

// selectDirectory is resolveDirectory without the exits: it returns an error
// (errADCancelled when the user backs out of the picker) instead.
func selectDirectory(profile, region, directoryFlag string) (string, error) {
	directoryID := directoryFlag
	if directoryID == "" {
		dirs, err := aws.ListManagedADDirectories(profile, region)
		if err != nil {
			return "", fmt.Errorf("listing directories: %w", err)
		}
		switch len(dirs) {
		case 0:
			return "", errors.New("no AWS Managed Microsoft AD directories found")
		case 1:
			directoryID = dirs[0].ID
		default:
			items := make([]string, len(dirs))
			for i, d := range dirs {
				items[i] = d.DisplayName()
			}
			picked, err := tui.RunPicker("Select Directory", items)
			if err != nil {
				return "", err
			}
			if picked == "" {
				return "", errADCancelled
			}
			for _, d := range dirs {
				if d.DisplayName() == picked {
					directoryID = d.ID
					break
				}
			}
		}
	}

	status, err := aws.DirectoryDataAccessStatus(directoryID, profile, region)
	if err != nil {
		return "", fmt.Errorf("checking Directory Data access: %w", err)
	}
	if status != "Enabled" {
		return "", fmt.Errorf("Directory Data access is %s for %s.\n"+
			"act ad uses the AWS Directory Service Data API, which must be enabled per directory:\n"+
			"  aws ds enable-directory-data-access --directory-id %s", status, directoryID, directoryID)
	}
	return directoryID, nil
}

// pickADUser returns name if non-empty, otherwise lists users and runs the
// interactive picker. It returns errADCancelled on an empty pick.
func pickADUser(c adContext, name string) (string, error) {
	if name != "" {
		return name, nil
	}
	users, err := aws.ListADUsers(c.directoryID, c.profile, c.region)
	if err != nil {
		return "", fmt.Errorf("listing users: %w", err)
	}
	if len(users) == 0 {
		return "", errors.New("no users found")
	}
	items := make([]string, len(users))
	for i, u := range users {
		items[i] = u.DisplayName()
	}
	picked, err := tui.RunPicker("Select User", items)
	if err != nil {
		return "", err
	}
	if picked == "" {
		return "", errADCancelled
	}
	for _, u := range users {
		if u.DisplayName() == picked {
			return u.SAMAccountName, nil
		}
	}
	return "", errADCancelled
}

// pickADGroup returns name if non-empty, otherwise lists groups and runs the
// interactive picker. It returns errADCancelled on an empty pick.
func pickADGroup(c adContext, name string) (string, error) {
	if name != "" {
		return name, nil
	}
	groups, err := aws.ListADGroups(c.directoryID, c.profile, c.region)
	if err != nil {
		return "", fmt.Errorf("listing groups: %w", err)
	}
	if len(groups) == 0 {
		return "", errors.New("no groups found")
	}
	items := make([]string, len(groups))
	for i, g := range groups {
		items[i] = g.DisplayName()
	}
	picked, err := tui.RunPicker("Select Group", items)
	if err != nil {
		return "", err
	}
	if picked == "" {
		return "", errADCancelled
	}
	for _, g := range groups {
		if g.DisplayName() == picked {
			return g.SAMAccountName, nil
		}
	}
	return "", errADCancelled
}

// printAttr prints a "Key:   value" line, skipping empty values.
func printAttr(key, value string) {
	if value == "" {
		return
	}
	fmt.Printf("%-20s %s\n", key+":", value)
}

func adUserList(c adContext, args []string) error {
	users, err := aws.ListADUsers(c.directoryID, c.profile, c.region)
	if err != nil {
		return fmt.Errorf("listing users: %w", err)
	}
	fmt.Printf("%-30s %-30s %s\n", "USER", "NAME", "STATE")
	for _, u := range users {
		fmt.Println(u.DisplayName())
	}
	return nil
}

func adUserShow(c adContext, args []string) error {
	name, err := pickADUser(c, firstArg(args))
	if err != nil {
		return err
	}
	u, err := aws.DescribeADUser(c.directoryID, name, c.profile, c.region)
	if err != nil {
		return fmt.Errorf("describing user: %w", err)
	}
	state := "disabled"
	if u.Enabled {
		state = "enabled"
	}
	printAttr("SAMAccountName", u.SAMAccountName)
	printAttr("SID", u.SID)
	printAttr("DistinguishedName", u.DistinguishedName)
	printAttr("UserPrincipalName", u.UserPrincipalName)
	printAttr("EmailAddress", u.EmailAddress)
	printAttr("GivenName", u.GivenName)
	printAttr("Surname", u.Surname)
	printAttr("Enabled", state)
	return nil
}

func adUserGroups(c adContext, args []string) error {
	name, err := pickADUser(c, firstArg(args))
	if err != nil {
		return err
	}
	groups, err := aws.ListADGroupsForMember(c.directoryID, name, c.profile, c.region)
	if err != nil {
		return fmt.Errorf("listing groups for user: %w", err)
	}
	if len(groups) == 0 {
		fmt.Println("No groups.")
		return nil
	}
	fmt.Printf("%-40s %-14s %s\n", "GROUP", "TYPE", "SCOPE")
	for _, g := range groups {
		fmt.Println(g.DisplayName())
	}
	return nil
}

func adGroupList(c adContext, args []string) error {
	groups, err := aws.ListADGroups(c.directoryID, c.profile, c.region)
	if err != nil {
		return fmt.Errorf("listing groups: %w", err)
	}
	fmt.Printf("%-40s %-14s %s\n", "GROUP", "TYPE", "SCOPE")
	for _, g := range groups {
		fmt.Println(g.DisplayName())
	}
	return nil
}

func adGroupShow(c adContext, args []string) error {
	name, err := pickADGroup(c, firstArg(args))
	if err != nil {
		return err
	}
	g, err := aws.DescribeADGroup(c.directoryID, name, c.profile, c.region)
	if err != nil {
		return fmt.Errorf("describing group: %w", err)
	}
	printAttr("SAMAccountName", g.SAMAccountName)
	printAttr("SID", g.SID)
	printAttr("DistinguishedName", g.DistinguishedName)
	printAttr("GroupType", g.GroupType)
	printAttr("GroupScope", g.GroupScope)
	return nil
}

func adGroupMembers(c adContext, args []string) error {
	name, err := pickADGroup(c, firstArg(args))
	if err != nil {
		return err
	}
	members, err := aws.ListADGroupMembers(c.directoryID, name, c.profile, c.region)
	if err != nil {
		return fmt.Errorf("listing group members: %w", err)
	}
	if len(members) == 0 {
		fmt.Println("No members.")
		return nil
	}
	fmt.Printf("%-40s %-8s %s\n", "MEMBER", "TYPE", "SID")
	for _, m := range members {
		fmt.Printf("%-40s %-8s %s\n", m.SAMAccountName, m.MemberType, m.SID)
	}
	return nil
}

// adUsageError builds the error for a wrong positional count.
func adUsageError(usage string) error {
	return fmt.Errorf("usage: act ad %s", usage)
}

// requireADName returns the single required positional in one-shot mode.
func requireADName(names []string, usage string) (string, error) {
	if len(names) != 1 {
		return "", adUsageError(usage)
	}
	return names[0], nil
}

// optionalADName returns the optional single positional ("" when omitted).
func optionalADName(names []string, usage string) (string, error) {
	if len(names) > 1 {
		return "", adUsageError(usage)
	}
	return firstArg(names), nil
}

// promptADName asks for a required name in interactive mode; an empty
// answer cancels.
func promptADName(label string) (string, error) {
	name, err := promptLine(os.Stdin, os.Stderr, label)
	if err != nil {
		return "", err
	}
	if name == "" {
		return "", errADCancelled
	}
	return name, nil
}

func adUserCreate(c adContext, args []string) error {
	const usage = "user create <sam-account-name> [--given-name X] [--surname Y] [--email Z] [--no-password] [--password-stdin]"
	fs := flag.NewFlagSet("ad user create", flag.ContinueOnError)
	givenName := fs.String("given-name", "", "")
	surname := fs.String("surname", "", "")
	email := fs.String("email", "", "")
	noPassword := fs.Bool("no-password", false, "")
	passwordStdin := fs.Bool("password-stdin", false, "")
	names, err := parseADArgs(fs, args, map[string]bool{"no-password": true, "password-stdin": true})
	if err != nil {
		return err
	}
	if *noPassword && *passwordStdin {
		return errors.New("--no-password and --password-stdin cannot be used together")
	}

	var sam string
	if c.interactive {
		if sam, err = promptADName("SAM account name"); err != nil {
			return err
		}
		for _, f := range []struct {
			label string
			dst   *string
		}{{"Given name (optional)", givenName}, {"Surname (optional)", surname}, {"Email (optional)", email}} {
			if *f.dst, err = promptLine(os.Stdin, os.Stderr, f.label); err != nil {
				return err
			}
		}
	} else if sam, err = requireADName(names, usage); err != nil {
		return err
	}

	// Read the password before creating the user so a mismatch or a
	// non-terminal stdin cannot leave a disabled user behind.
	var password string
	if !*noPassword {
		if password, err = readNewPassword(*passwordStdin); err != nil {
			return err
		}
	}

	if err := aws.CreateADUser(c.directoryID, sam, *givenName, *surname, *email, c.profile, c.region); err != nil {
		return fmt.Errorf("creating user: %w", err)
	}
	fmt.Printf("Created user %s in %s\n", sam, c.directoryID)
	if *noPassword {
		fmt.Printf("User %s is disabled until a password is set: act ad user reset-password %s\n", sam, sam)
		return nil
	}
	if err := aws.ResetADUserPassword(c.directoryID, sam, password, c.profile, c.region); err != nil {
		return fmt.Errorf("user %s was created but setting the password failed (the user is disabled; retry with: act ad user reset-password %s): %w", sam, sam, err)
	}
	fmt.Printf("Password set; user %s is enabled.\n", sam)
	return nil
}

func adUserResetPassword(c adContext, args []string) error {
	const usage = "user reset-password [sam-account-name] [--password-stdin]"
	fs := flag.NewFlagSet("ad user reset-password", flag.ContinueOnError)
	passwordStdin := fs.Bool("password-stdin", false, "")
	names, err := parseADArgs(fs, args, map[string]bool{"password-stdin": true})
	if err != nil {
		return err
	}
	given, err := optionalADName(names, usage)
	if err != nil {
		return err
	}
	name, err := pickADUser(c, given)
	if err != nil {
		return err
	}
	password, err := readNewPassword(*passwordStdin)
	if err != nil {
		return err
	}
	if err := aws.ResetADUserPassword(c.directoryID, name, password, c.profile, c.region); err != nil {
		return fmt.Errorf("resetting password: %w", err)
	}
	fmt.Printf("Password reset for %s (the account is now enabled).\n", name)
	return nil
}

func adUserDisable(c adContext, args []string) error {
	const usage = "user disable [sam-account-name] [--yes]"
	fs := flag.NewFlagSet("ad user disable", flag.ContinueOnError)
	yes := fs.Bool("yes", false, "")
	names, err := parseADArgs(fs, args, map[string]bool{"yes": true})
	if err != nil {
		return err
	}
	given, err := optionalADName(names, usage)
	if err != nil {
		return err
	}
	name, err := pickADUser(c, given)
	if err != nil {
		return err
	}
	if err := confirmADDestructive(*yes, "disable user", name); err != nil {
		return err
	}
	if err := aws.DisableADUser(c.directoryID, name, c.profile, c.region); err != nil {
		return fmt.Errorf("disabling user: %w", err)
	}
	fmt.Printf("Disabled user %s.\n", name)
	return nil
}

func adUserDelete(c adContext, args []string) error {
	const usage = "user delete [sam-account-name] [--yes]"
	fs := flag.NewFlagSet("ad user delete", flag.ContinueOnError)
	yes := fs.Bool("yes", false, "")
	names, err := parseADArgs(fs, args, map[string]bool{"yes": true})
	if err != nil {
		return err
	}
	given, err := optionalADName(names, usage)
	if err != nil {
		return err
	}
	name, err := pickADUser(c, given)
	if err != nil {
		return err
	}
	if err := confirmADDestructive(*yes, "delete user", name); err != nil {
		return err
	}
	if err := aws.DeleteADUser(c.directoryID, name, c.profile, c.region); err != nil {
		return fmt.Errorf("deleting user: %w", err)
	}
	fmt.Printf("Deleted user %s.\n", name)
	return nil
}

func adGroupCreate(c adContext, args []string) error {
	const usage = "group create <group-name> [--scope DomainLocal|Global|Universal] [--type Security|Distribution]"
	fs := flag.NewFlagSet("ad group create", flag.ContinueOnError)
	scope := fs.String("scope", "", "")
	groupType := fs.String("type", "", "")
	names, err := parseADArgs(fs, args, nil)
	if err != nil {
		return err
	}
	var name string
	if c.interactive {
		if name, err = promptADName("Group name"); err != nil {
			return err
		}
	} else if name, err = requireADName(names, usage); err != nil {
		return err
	}
	if err := aws.CreateADGroup(c.directoryID, name, *scope, *groupType, c.profile, c.region); err != nil {
		return fmt.Errorf("creating group: %w", err)
	}
	fmt.Printf("Created group %s in %s\n", name, c.directoryID)
	return nil
}

func adGroupDelete(c adContext, args []string) error {
	const usage = "group delete [group-name] [--yes]"
	fs := flag.NewFlagSet("ad group delete", flag.ContinueOnError)
	yes := fs.Bool("yes", false, "")
	names, err := parseADArgs(fs, args, map[string]bool{"yes": true})
	if err != nil {
		return err
	}
	given, err := optionalADName(names, usage)
	if err != nil {
		return err
	}
	name, err := pickADGroup(c, given)
	if err != nil {
		return err
	}
	if err := confirmADDestructive(*yes, "delete group", name); err != nil {
		return err
	}
	if err := aws.DeleteADGroup(c.directoryID, name, c.profile, c.region); err != nil {
		return fmt.Errorf("deleting group: %w", err)
	}
	fmt.Printf("Deleted group %s.\n", name)
	return nil
}

func adGroupAddMember(c adContext, args []string) error {
	const usage = "group add-member <group-name> <member-name>"
	group, member, err := groupAndMember(c, args, usage, func(string) (string, error) { return pickADUser(c, "") })
	if err != nil {
		return err
	}
	if err := aws.AddADGroupMember(c.directoryID, group, member, c.profile, c.region); err != nil {
		return fmt.Errorf("adding member: %w", err)
	}
	fmt.Printf("Added %s to group %s.\n", member, group)
	return nil
}

func adGroupRemoveMember(c adContext, args []string) error {
	const usage = "group remove-member <group-name> <member-name>"
	pickMember := func(group string) (string, error) {
		members, err := aws.ListADGroupMembers(c.directoryID, group, c.profile, c.region)
		if err != nil {
			return "", fmt.Errorf("listing group members: %w", err)
		}
		if len(members) == 0 {
			return "", nil
		}
		items := make([]string, len(members))
		for i, m := range members {
			items[i] = fmt.Sprintf("%-40s %s", m.SAMAccountName, m.MemberType)
		}
		picked, err := tui.RunPicker("Select Member to Remove", items)
		if err != nil {
			return "", err
		}
		for i, it := range items {
			if it == picked {
				return members[i].SAMAccountName, nil
			}
		}
		return "", errADCancelled
	}
	group, member, err := groupAndMember(c, args, usage, pickMember)
	if err != nil {
		return err
	}
	if member == "" && c.interactive {
		fmt.Println("No members.")
		return nil
	}
	if err := aws.RemoveADGroupMember(c.directoryID, group, member, c.profile, c.region); err != nil {
		return fmt.Errorf("removing member: %w", err)
	}
	fmt.Printf("Removed %s from group %s.\n", member, group)
	return nil
}

// groupAndMember resolves the (group, member) pair for add-member and
// remove-member. One-shot mode requires both positionals; the session picks
// the group and then calls pickMember. pickMember may return "" with a nil
// error to mean there is nothing to pick.
func groupAndMember(c adContext, args []string, usage string, pickMember func(group string) (string, error)) (group, member string, err error) {
	names, err := parseADArgs(flag.NewFlagSet("ad "+usage, flag.ContinueOnError), args, nil)
	if err != nil {
		return "", "", err
	}
	if !c.interactive {
		if len(names) != 2 {
			return "", "", adUsageError(usage)
		}
		return names[0], names[1], nil
	}
	if group, err = pickADGroup(c, ""); err != nil {
		return "", "", err
	}
	member, err = pickMember(group)
	return group, member, err
}
