package aws

import (
	"fmt"
	"regexp"
	"strings"
)

var directoryIDPattern = regexp.MustCompile(`^d-[0-9a-f]{10}$`)

// ValidateDirectoryID checks that id looks like an AWS Directory Service
// directory ID (d-xxxxxxxxxx) so it can never be parsed as a CLI option.
func ValidateDirectoryID(id string) error {
	if !directoryIDPattern.MatchString(id) {
		return fmt.Errorf("invalid directory ID %q (expected d-xxxxxxxxxx)", id)
	}
	return nil
}

// ValidateADName rejects empty names and names starting with "-" so a
// user-supplied name can never be parsed by the aws CLI as an option.
func ValidateADName(name string) error {
	if name == "" || strings.HasPrefix(name, "-") {
		return fmt.Errorf("invalid name %q (must be non-empty and not start with '-')", name)
	}
	return nil
}

// withProfileRegion appends --profile/--region when non-empty.
func withProfileRegion(args []string, profile, region string) []string {
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	if region != "" {
		args = append(args, "--region", region)
	}
	return args
}

func describeDirectoriesArgs(profile, region string) []string {
	return withProfileRegion([]string{"ds", "describe-directories", "--output", "json"}, profile, region)
}

func directoryDataAccessArgs(directoryID, profile, region string) []string {
	return withProfileRegion([]string{"ds", "describe-directory-data-access",
		"--directory-id", directoryID, "--output", "json"}, profile, region)
}

func listADUsersArgs(directoryID, profile, region string) []string {
	return withProfileRegion([]string{"ds-data", "list-users",
		"--directory-id", directoryID, "--output", "json"}, profile, region)
}

func describeADUserArgs(directoryID, samAccountName, profile, region string) []string {
	return withProfileRegion([]string{"ds-data", "describe-user",
		"--directory-id", directoryID, "--sam-account-name", samAccountName, "--output", "json"}, profile, region)
}

func listADGroupsForMemberArgs(directoryID, samAccountName, profile, region string) []string {
	return withProfileRegion([]string{"ds-data", "list-groups-for-member",
		"--directory-id", directoryID, "--sam-account-name", samAccountName, "--output", "json"}, profile, region)
}

func listADGroupsArgs(directoryID, profile, region string) []string {
	return withProfileRegion([]string{"ds-data", "list-groups",
		"--directory-id", directoryID, "--output", "json"}, profile, region)
}

func describeADGroupArgs(directoryID, groupName, profile, region string) []string {
	return withProfileRegion([]string{"ds-data", "describe-group",
		"--directory-id", directoryID, "--sam-account-name", groupName, "--output", "json"}, profile, region)
}

func listADGroupMembersArgs(directoryID, groupName, profile, region string) []string {
	return withProfileRegion([]string{"ds-data", "list-group-members",
		"--directory-id", directoryID, "--sam-account-name", groupName, "--output", "json"}, profile, region)
}
