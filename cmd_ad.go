package main

import (
	"fmt"
	"os"

	"github.com/brunodasilvalenga/act/internal/aws"
	"github.com/brunodasilvalenga/act/internal/tui"
)

func runAD(profile, region string, subArgs []string) {
	subArgs, directoryFlag := parseDirectory(subArgs)

	if len(subArgs) == 0 {
		printADHelp()
		os.Exit(0)
	}

	// Validate the subcommand before making any AWS call.
	if len(subArgs) < 2 || !validADSubcommand(subArgs[0], subArgs[1]) {
		fmt.Fprintf(os.Stderr, "Unknown ad subcommand. Run 'act ad help' for usage.\n")
		os.Exit(1)
	}

	name := ""
	if len(subArgs) > 2 {
		name = subArgs[2]
	}

	directoryID := resolveDirectory(profile, region, directoryFlag)

	switch subArgs[0] + " " + subArgs[1] {
	case "user list":
		adUserList(directoryID, profile, region)
	case "user show":
		adUserShow(directoryID, profile, region, name)
	case "user groups":
		adUserGroups(directoryID, profile, region, name)
	case "group list":
		adGroupList(directoryID, profile, region)
	case "group show":
		adGroupShow(directoryID, profile, region, name)
	case "group members":
		adGroupMembers(directoryID, profile, region, name)
	}
}

func validADSubcommand(kind, action string) bool {
	switch kind {
	case "user":
		return action == "list" || action == "show" || action == "groups"
	case "group":
		return action == "list" || action == "show" || action == "members"
	}
	return false
}

// resolveDirectory returns the Managed AD directory ID to operate on: the
// --directory flag if given, otherwise the only Managed AD directory or a
// picker choice. It exits the process if no directory can be selected or if
// Directory Data access is not enabled for the directory.
func resolveDirectory(profile, region, directoryFlag string) string {
	directoryID := directoryFlag
	if directoryID == "" {
		dirs, err := aws.ListManagedADDirectories(profile, region)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error listing directories: %v\n", err)
			os.Exit(1)
		}
		switch len(dirs) {
		case 0:
			fmt.Fprintf(os.Stderr, "No AWS Managed Microsoft AD directories found.\n")
			os.Exit(1)
		case 1:
			directoryID = dirs[0].ID
		default:
			items := make([]string, len(dirs))
			for i, d := range dirs {
				items[i] = d.DisplayName()
			}
			picked, err := tui.RunPicker("Select Directory", items)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			if picked == "" {
				os.Exit(0)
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
		fmt.Fprintf(os.Stderr, "Error checking Directory Data access: %v\n", err)
		os.Exit(1)
	}
	if status != "Enabled" {
		fmt.Fprintf(os.Stderr, "Error: Directory Data access is %s for %s.\n", status, directoryID)
		fmt.Fprintf(os.Stderr, "act ad uses the AWS Directory Service Data API, which must be enabled per directory:\n")
		fmt.Fprintf(os.Stderr, "  aws ds enable-directory-data-access --directory-id %s\n", directoryID)
		os.Exit(1)
	}
	return directoryID
}

// pickADUser returns name if non-empty, otherwise lists users and runs the
// interactive picker. It exits the process on errors or an empty pick.
func pickADUser(directoryID, profile, region, name string) string {
	if name != "" {
		return name
	}
	users, err := aws.ListADUsers(directoryID, profile, region)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing users: %v\n", err)
		os.Exit(1)
	}
	if len(users) == 0 {
		fmt.Fprintf(os.Stderr, "No users found.\n")
		os.Exit(0)
	}
	items := make([]string, len(users))
	for i, u := range users {
		items[i] = u.DisplayName()
	}
	picked, err := tui.RunPicker("Select User", items)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if picked == "" {
		os.Exit(0)
	}
	for _, u := range users {
		if u.DisplayName() == picked {
			return u.SAMAccountName
		}
	}
	return ""
}

// pickADGroup returns name if non-empty, otherwise lists groups and runs the
// interactive picker. It exits the process on errors or an empty pick.
func pickADGroup(directoryID, profile, region, name string) string {
	if name != "" {
		return name
	}
	groups, err := aws.ListADGroups(directoryID, profile, region)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing groups: %v\n", err)
		os.Exit(1)
	}
	if len(groups) == 0 {
		fmt.Fprintf(os.Stderr, "No groups found.\n")
		os.Exit(0)
	}
	items := make([]string, len(groups))
	for i, g := range groups {
		items[i] = g.DisplayName()
	}
	picked, err := tui.RunPicker("Select Group", items)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if picked == "" {
		os.Exit(0)
	}
	for _, g := range groups {
		if g.DisplayName() == picked {
			return g.SAMAccountName
		}
	}
	return ""
}

// printAttr prints a "Key:   value" line, skipping empty values.
func printAttr(key, value string) {
	if value == "" {
		return
	}
	fmt.Printf("%-20s %s\n", key+":", value)
}

func adUserList(directoryID, profile, region string) {
	users, err := aws.ListADUsers(directoryID, profile, region)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing users: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("%-30s %-30s %s\n", "USER", "NAME", "STATE")
	for _, u := range users {
		fmt.Println(u.DisplayName())
	}
}

func adUserShow(directoryID, profile, region, name string) {
	name = pickADUser(directoryID, profile, region, name)
	u, err := aws.DescribeADUser(directoryID, name, profile, region)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error describing user: %v\n", err)
		os.Exit(1)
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
}

func adUserGroups(directoryID, profile, region, name string) {
	name = pickADUser(directoryID, profile, region, name)
	groups, err := aws.ListADGroupsForMember(directoryID, name, profile, region)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing groups for user: %v\n", err)
		os.Exit(1)
	}
	if len(groups) == 0 {
		fmt.Println("No groups.")
		return
	}
	fmt.Printf("%-40s %-14s %s\n", "GROUP", "TYPE", "SCOPE")
	for _, g := range groups {
		fmt.Println(g.DisplayName())
	}
}

func adGroupList(directoryID, profile, region string) {
	groups, err := aws.ListADGroups(directoryID, profile, region)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing groups: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("%-40s %-14s %s\n", "GROUP", "TYPE", "SCOPE")
	for _, g := range groups {
		fmt.Println(g.DisplayName())
	}
}

func adGroupShow(directoryID, profile, region, name string) {
	name = pickADGroup(directoryID, profile, region, name)
	g, err := aws.DescribeADGroup(directoryID, name, profile, region)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error describing group: %v\n", err)
		os.Exit(1)
	}
	printAttr("SAMAccountName", g.SAMAccountName)
	printAttr("SID", g.SID)
	printAttr("DistinguishedName", g.DistinguishedName)
	printAttr("GroupType", g.GroupType)
	printAttr("GroupScope", g.GroupScope)
}

func adGroupMembers(directoryID, profile, region, name string) {
	name = pickADGroup(directoryID, profile, region, name)
	members, err := aws.ListADGroupMembers(directoryID, name, profile, region)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing group members: %v\n", err)
		os.Exit(1)
	}
	if len(members) == 0 {
		fmt.Println("No members.")
		return
	}
	fmt.Printf("%-40s %-8s %s\n", "MEMBER", "TYPE", "SID")
	for _, m := range members {
		fmt.Printf("%-40s %-8s %s\n", m.SAMAccountName, m.MemberType, m.SID)
	}
}
