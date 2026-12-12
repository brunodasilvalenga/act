package aws

import (
	"encoding/json"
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

// groupScopes and groupTypes are the values `aws ds-data create-group`
// accepts for --group-scope and --group-type.
var (
	groupScopes = []string{"DomainLocal", "Global", "Universal", "BuiltinLocal"}
	groupTypes  = []string{"Distribution", "Security"}
)

func validateOneOf(kind, value string, allowed []string) error {
	if value == "" {
		return nil
	}
	for _, a := range allowed {
		if value == a {
			return nil
		}
	}
	return fmt.Errorf("invalid group %s %q (expected one of: %s)", kind, value, strings.Join(allowed, ", "))
}

// ValidateGroupScope accepts the empty string (API default) or a scope
// supported by aws ds-data create-group.
func ValidateGroupScope(scope string) error {
	return validateOneOf("scope", scope, groupScopes)
}

// ValidateGroupType accepts the empty string (API default) or a type
// supported by aws ds-data create-group.
func ValidateGroupType(groupType string) error {
	return validateOneOf("type", groupType, groupTypes)
}

// Optional values use the --flag=value form (one argv element) so a value
// beginning with "-" can never be read as an option.
func createADUserArgs(directoryID, sam, givenName, surname, email, profile, region string) []string {
	args := []string{"ds-data", "create-user",
		"--directory-id", directoryID, "--sam-account-name", sam}
	if givenName != "" {
		args = append(args, "--given-name="+givenName)
	}
	if surname != "" {
		args = append(args, "--surname="+surname)
	}
	if email != "" {
		args = append(args, "--email-address="+email)
	}
	return withProfileRegion(append(args, "--output", "json"), profile, region)
}

func disableADUserArgs(directoryID, sam, profile, region string) []string {
	return withProfileRegion([]string{"ds-data", "disable-user",
		"--directory-id", directoryID, "--sam-account-name", sam, "--output", "json"}, profile, region)
}

func deleteADUserArgs(directoryID, sam, profile, region string) []string {
	return withProfileRegion([]string{"ds-data", "delete-user",
		"--directory-id", directoryID, "--sam-account-name", sam, "--output", "json"}, profile, region)
}

func createADGroupArgs(directoryID, name, scope, groupType, profile, region string) []string {
	args := []string{"ds-data", "create-group",
		"--directory-id", directoryID, "--sam-account-name", name}
	if scope != "" {
		args = append(args, "--group-scope="+scope)
	}
	if groupType != "" {
		args = append(args, "--group-type="+groupType)
	}
	return withProfileRegion(append(args, "--output", "json"), profile, region)
}

func deleteADGroupArgs(directoryID, name, profile, region string) []string {
	return withProfileRegion([]string{"ds-data", "delete-group",
		"--directory-id", directoryID, "--sam-account-name", name, "--output", "json"}, profile, region)
}

func addADGroupMemberArgs(directoryID, group, member, profile, region string) []string {
	return withProfileRegion([]string{"ds-data", "add-group-member",
		"--directory-id", directoryID, "--group-name", group, "--member-name", member, "--output", "json"}, profile, region)
}

func removeADGroupMemberArgs(directoryID, group, member, profile, region string) []string {
	return withProfileRegion([]string{"ds-data", "remove-group-member",
		"--directory-id", directoryID, "--group-name", group, "--member-name", member, "--output", "json"}, profile, region)
}

// resetUserPasswordArgs builds the argv for aws ds reset-user-password.
// The password is NOT in argv: inputFile is a path to a JSON request file.
func resetUserPasswordArgs(inputFile, profile, region string) []string {
	return withProfileRegion([]string{"ds", "reset-user-password",
		"--cli-input-json", "file://" + inputFile, "--output", "json"}, profile, region)
}

// resetUserPasswordInput returns the JSON request body for
// aws ds reset-user-password.
func resetUserPasswordInput(directoryID, userName, newPassword string) ([]byte, error) {
	return json.Marshal(struct {
		DirectoryId string
		UserName    string
		NewPassword string
	}{directoryID, userName, newPassword})
}
