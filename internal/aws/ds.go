package aws

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Directory struct {
	ID        string
	Name      string
	ShortName string
	Edition   string
	Stage     string
}

func (d Directory) DisplayName() string {
	return fmt.Sprintf("%-14s %-40s %-12s %s", d.ID, d.Name, d.Edition, d.Stage)
}

type ADUser struct {
	SAMAccountName    string
	SID               string
	GivenName         string
	Surname           string
	DistinguishedName string
	UserPrincipalName string
	EmailAddress      string
	Enabled           bool
}

func (u ADUser) DisplayName() string {
	state := "disabled"
	if u.Enabled {
		state = "enabled"
	}
	name := strings.TrimSpace(u.GivenName + " " + u.Surname)
	return fmt.Sprintf("%-30s %-30s %s", u.SAMAccountName, name, state)
}

type ADGroup struct {
	SAMAccountName    string
	SID               string
	GroupType         string
	GroupScope        string
	DistinguishedName string
}

func (g ADGroup) DisplayName() string {
	return fmt.Sprintf("%-40s %-14s %s", g.SAMAccountName, g.GroupType, g.GroupScope)
}

type ADGroupMember struct {
	SAMAccountName string
	SID            string
	MemberType     string
}

type describeDirectoriesOutput struct {
	DirectoryDescriptions []struct {
		DirectoryID string `json:"DirectoryId"`
		Name        string `json:"Name"`
		ShortName   string `json:"ShortName"`
		Type        string `json:"Type"`
		Edition     string `json:"Edition"`
		Stage       string `json:"Stage"`
	} `json:"DirectoryDescriptions"`
}

type dataAccessOutput struct {
	DataAccessStatus string `json:"DataAccessStatus"`
}

type adUserJSON struct {
	SAMAccountName    string `json:"SAMAccountName"`
	SID               string `json:"SID"`
	GivenName         string `json:"GivenName"`
	Surname           string `json:"Surname"`
	DistinguishedName string `json:"DistinguishedName"`
	UserPrincipalName string `json:"UserPrincipalName"`
	EmailAddress      string `json:"EmailAddress"`
	Enabled           bool   `json:"Enabled"`
}

type adGroupJSON struct {
	SAMAccountName    string `json:"SAMAccountName"`
	SID               string `json:"SID"`
	GroupType         string `json:"GroupType"`
	GroupScope        string `json:"GroupScope"`
	DistinguishedName string `json:"DistinguishedName"`
}

// parseDirectories returns only AWS Managed Microsoft AD directories.
func parseDirectories(data []byte) ([]Directory, error) {
	var result describeDirectoriesOutput
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse directories output: %w", err)
	}
	var dirs []Directory
	for _, d := range result.DirectoryDescriptions {
		if d.Type != "MicrosoftAD" {
			continue
		}
		dirs = append(dirs, Directory{
			ID:        d.DirectoryID,
			Name:      d.Name,
			ShortName: d.ShortName,
			Edition:   d.Edition,
			Stage:     d.Stage,
		})
	}
	return dirs, nil
}

func parseDataAccessStatus(data []byte) (string, error) {
	var result dataAccessOutput
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("failed to parse directory data access output: %w", err)
	}
	return result.DataAccessStatus, nil
}

func parseADUsers(data []byte) ([]ADUser, error) {
	var result struct {
		Users []adUserJSON `json:"Users"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse users output: %w", err)
	}
	var users []ADUser
	for _, u := range result.Users {
		users = append(users, ADUser(u))
	}
	return users, nil
}

func parseADUser(data []byte) (ADUser, error) {
	var u adUserJSON
	if err := json.Unmarshal(data, &u); err != nil {
		return ADUser{}, fmt.Errorf("failed to parse user output: %w", err)
	}
	return ADUser(u), nil
}

func parseADGroups(data []byte) ([]ADGroup, error) {
	var result struct {
		Groups []adGroupJSON `json:"Groups"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse groups output: %w", err)
	}
	var groups []ADGroup
	for _, g := range result.Groups {
		groups = append(groups, ADGroup(g))
	}
	return groups, nil
}

func parseADGroup(data []byte) (ADGroup, error) {
	var g adGroupJSON
	if err := json.Unmarshal(data, &g); err != nil {
		return ADGroup{}, fmt.Errorf("failed to parse group output: %w", err)
	}
	return ADGroup(g), nil
}

func parseADGroupMembers(data []byte) ([]ADGroupMember, error) {
	var result struct {
		Members []struct {
			SAMAccountName string `json:"SAMAccountName"`
			SID            string `json:"SID"`
			MemberType     string `json:"MemberType"`
		} `json:"Members"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse group members output: %w", err)
	}
	var members []ADGroupMember
	for _, m := range result.Members {
		members = append(members, ADGroupMember(m))
	}
	return members, nil
}

// dsOutput runs the aws CLI with args and returns stdout, surfacing the
// CLI's stderr as the error text on a non-zero exit.
func dsOutput(args []string) ([]byte, error) {
	cmd := exec.Command("aws", args...)
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("aws cli error: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, err
	}
	return out, nil
}

// ListManagedADDirectories lists AWS Managed Microsoft AD directories.
func ListManagedADDirectories(profile, region string) ([]Directory, error) {
	out, err := dsOutput(describeDirectoriesArgs(profile, region))
	if err != nil {
		return nil, err
	}
	return parseDirectories(out)
}

// DirectoryDataAccessStatus returns the Directory Data access status
// (Enabled, Disabled, Enabling, Disabling or Failed) for a directory.
func DirectoryDataAccessStatus(directoryID, profile, region string) (string, error) {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return "", err
	}
	out, err := dsOutput(directoryDataAccessArgs(directoryID, profile, region))
	if err != nil {
		return "", err
	}
	return parseDataAccessStatus(out)
}

func ListADUsers(directoryID, profile, region string) ([]ADUser, error) {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return nil, err
	}
	out, err := dsOutput(listADUsersArgs(directoryID, profile, region))
	if err != nil {
		return nil, err
	}
	return parseADUsers(out)
}

func DescribeADUser(directoryID, samAccountName, profile, region string) (ADUser, error) {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return ADUser{}, err
	}
	if err := ValidateADName(samAccountName); err != nil {
		return ADUser{}, err
	}
	out, err := dsOutput(describeADUserArgs(directoryID, samAccountName, profile, region))
	if err != nil {
		return ADUser{}, err
	}
	return parseADUser(out)
}

func ListADGroupsForMember(directoryID, samAccountName, profile, region string) ([]ADGroup, error) {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return nil, err
	}
	if err := ValidateADName(samAccountName); err != nil {
		return nil, err
	}
	out, err := dsOutput(listADGroupsForMemberArgs(directoryID, samAccountName, profile, region))
	if err != nil {
		return nil, err
	}
	return parseADGroups(out)
}

func ListADGroups(directoryID, profile, region string) ([]ADGroup, error) {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return nil, err
	}
	out, err := dsOutput(listADGroupsArgs(directoryID, profile, region))
	if err != nil {
		return nil, err
	}
	return parseADGroups(out)
}

func DescribeADGroup(directoryID, groupName, profile, region string) (ADGroup, error) {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return ADGroup{}, err
	}
	if err := ValidateADName(groupName); err != nil {
		return ADGroup{}, err
	}
	out, err := dsOutput(describeADGroupArgs(directoryID, groupName, profile, region))
	if err != nil {
		return ADGroup{}, err
	}
	return parseADGroup(out)
}

func ListADGroupMembers(directoryID, groupName, profile, region string) ([]ADGroupMember, error) {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return nil, err
	}
	if err := ValidateADName(groupName); err != nil {
		return nil, err
	}
	out, err := dsOutput(listADGroupMembersArgs(directoryID, groupName, profile, region))
	if err != nil {
		return nil, err
	}
	return parseADGroupMembers(out)
}

// CreateADUser creates a user. The user is disabled until a password is set
// (see ResetADUserPassword). Empty optional attributes are omitted.
func CreateADUser(directoryID, samAccountName, givenName, surname, email, profile, region string) error {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return err
	}
	if err := ValidateADName(samAccountName); err != nil {
		return err
	}
	_, err := dsOutput(createADUserArgs(directoryID, samAccountName, givenName, surname, email, profile, region))
	return err
}

func DisableADUser(directoryID, samAccountName, profile, region string) error {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return err
	}
	if err := ValidateADName(samAccountName); err != nil {
		return err
	}
	_, err := dsOutput(disableADUserArgs(directoryID, samAccountName, profile, region))
	return err
}

func DeleteADUser(directoryID, samAccountName, profile, region string) error {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return err
	}
	if err := ValidateADName(samAccountName); err != nil {
		return err
	}
	_, err := dsOutput(deleteADUserArgs(directoryID, samAccountName, profile, region))
	return err
}

// CreateADGroup creates a group. scope and groupType may be empty to use the
// API defaults.
func CreateADGroup(directoryID, groupName, scope, groupType, profile, region string) error {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return err
	}
	if err := ValidateADName(groupName); err != nil {
		return err
	}
	if err := ValidateGroupScope(scope); err != nil {
		return err
	}
	if err := ValidateGroupType(groupType); err != nil {
		return err
	}
	_, err := dsOutput(createADGroupArgs(directoryID, groupName, scope, groupType, profile, region))
	return err
}

func DeleteADGroup(directoryID, groupName, profile, region string) error {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return err
	}
	if err := ValidateADName(groupName); err != nil {
		return err
	}
	_, err := dsOutput(deleteADGroupArgs(directoryID, groupName, profile, region))
	return err
}

func AddADGroupMember(directoryID, groupName, memberName, profile, region string) error {
	if err := validateGroupMemberInputs(directoryID, groupName, memberName); err != nil {
		return err
	}
	_, err := dsOutput(addADGroupMemberArgs(directoryID, groupName, memberName, profile, region))
	return err
}

func RemoveADGroupMember(directoryID, groupName, memberName, profile, region string) error {
	if err := validateGroupMemberInputs(directoryID, groupName, memberName); err != nil {
		return err
	}
	_, err := dsOutput(removeADGroupMemberArgs(directoryID, groupName, memberName, profile, region))
	return err
}

func validateGroupMemberInputs(directoryID, groupName, memberName string) error {
	if err := ValidateDirectoryID(directoryID); err != nil {
		return err
	}
	if err := ValidateADName(groupName); err != nil {
		return err
	}
	return ValidateADName(memberName)
}

// ResetADUserPassword sets a new password for a user; AWS also enables a
// disabled account as a side effect. The password reaches the aws CLI
// through a temp request file (mode 0600, never argv) that is removed before
// returning, and it never appears in a returned error.
func ResetADUserPassword(directoryID, userName, newPassword, profile, region string) error {
	if newPassword == "" {
		return errors.New("password must not be empty")
	}
	if err := ValidateDirectoryID(directoryID); err != nil {
		return err
	}
	if err := ValidateADName(userName); err != nil {
		return err
	}
	body, err := resetUserPasswordInput(directoryID, userName, newPassword)
	if err != nil {
		return errors.New("failed to build password reset request")
	}
	f, err := os.CreateTemp("", "act-ds-*.json")
	if err != nil {
		return fmt.Errorf("creating temporary request file: %w", err)
	}
	defer os.Remove(f.Name())
	_, werr := f.Write(body)
	cerr := f.Close()
	if werr != nil || cerr != nil {
		return errors.New("failed to write temporary request file")
	}
	if _, err := dsOutput(resetUserPasswordArgs(f.Name(), profile, region)); err != nil {
		// Defensive: never let the CLI's message echo the password.
		return errors.New(strings.ReplaceAll(err.Error(), newPassword, "[redacted]"))
	}
	return nil
}
