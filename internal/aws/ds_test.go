package aws

import (
	"reflect"
	"testing"
)

func TestValidateDirectoryID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "digits", id: "d-1234567890"},
		{name: "hex letters", id: "d-abcdef0123"},
		{name: "empty", id: "", wantErr: true},
		{name: "too short", id: "d-123", wantErr: true},
		{name: "uppercase prefix", id: "D-1234567890", wantErr: true},
		{name: "non-hex char", id: "d-123456789g", wantErr: true},
		{name: "option-like", id: "--profile", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDirectoryID(tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateDirectoryID(%q) error = %v, wantErr %v", tt.id, err, tt.wantErr)
			}
		})
	}
}

func TestValidateADName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "user", input: "jdoe"},
		{name: "group with space", input: "Domain Users"},
		{name: "empty", input: "", wantErr: true},
		{name: "leading dash", input: "-x", wantErr: true},
		{name: "option-like", input: "--directory-id", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateADName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateADName(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestDSArgBuilders(t *testing.T) {
	const dir = "d-1234567890"
	tests := []struct {
		name string
		fn   func(profile, region string) []string
		base []string
	}{
		{"describeDirectories", describeDirectoriesArgs,
			[]string{"ds", "describe-directories", "--output", "json"}},
		{"directoryDataAccess", func(p, r string) []string { return directoryDataAccessArgs(dir, p, r) },
			[]string{"ds", "describe-directory-data-access", "--directory-id", dir, "--output", "json"}},
		{"listADUsers", func(p, r string) []string { return listADUsersArgs(dir, p, r) },
			[]string{"ds-data", "list-users", "--directory-id", dir, "--output", "json"}},
		{"describeADUser", func(p, r string) []string { return describeADUserArgs(dir, "jdoe", p, r) },
			[]string{"ds-data", "describe-user", "--directory-id", dir, "--sam-account-name", "jdoe", "--output", "json"}},
		{"listADGroupsForMember", func(p, r string) []string { return listADGroupsForMemberArgs(dir, "jdoe", p, r) },
			[]string{"ds-data", "list-groups-for-member", "--directory-id", dir, "--sam-account-name", "jdoe", "--output", "json"}},
		{"listADGroups", func(p, r string) []string { return listADGroupsArgs(dir, p, r) },
			[]string{"ds-data", "list-groups", "--directory-id", dir, "--output", "json"}},
		{"describeADGroup", func(p, r string) []string { return describeADGroupArgs(dir, "sales", p, r) },
			[]string{"ds-data", "describe-group", "--directory-id", dir, "--sam-account-name", "sales", "--output", "json"}},
		{"listADGroupMembers", func(p, r string) []string { return listADGroupMembersArgs(dir, "sales", p, r) },
			[]string{"ds-data", "list-group-members", "--directory-id", dir, "--sam-account-name", "sales", "--output", "json"}},
	}
	for _, tt := range tests {
		t.Run(tt.name+" no profile/region", func(t *testing.T) {
			got := tt.fn("", "")
			if !reflect.DeepEqual(got, tt.base) {
				t.Errorf("got %v, want %v", got, tt.base)
			}
		})
		t.Run(tt.name+" with profile/region", func(t *testing.T) {
			want := append(append([]string{}, tt.base...), "--profile", "dev", "--region", "us-east-1")
			got := tt.fn("dev", "us-east-1")
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestParseDirectories(t *testing.T) {
	data := []byte(`{"DirectoryDescriptions":[
		{"DirectoryId":"d-1111111111","Name":"corp.example.com","ShortName":"CORP","Type":"MicrosoftAD","Edition":"Standard","Stage":"Active"},
		{"DirectoryId":"d-2222222222","Name":"simple.example.com","Type":"SimpleAD","Stage":"Active"},
		{"DirectoryId":"d-3333333333","Name":"conn.example.com","Type":"ADConnector","Stage":"Active"}
	]}`)
	got, err := parseDirectories(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []Directory{{ID: "d-1111111111", Name: "corp.example.com", ShortName: "CORP", Edition: "Standard", Stage: "Active"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := parseDirectories([]byte(`{not json`)); err == nil {
		t.Error("expected error on malformed JSON")
	}
}

func TestParseDataAccessStatus(t *testing.T) {
	got, err := parseDataAccessStatus([]byte(`{"DataAccessStatus":"Enabled"}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Enabled" {
		t.Errorf("got %q, want %q", got, "Enabled")
	}
	if _, err := parseDataAccessStatus([]byte(`{not json`)); err == nil {
		t.Error("expected error on malformed JSON")
	}
}

func TestParseADUsers(t *testing.T) {
	data := []byte(`{"Users":[
		{"SAMAccountName":"jdoe","SID":"S-1-5-21-1","GivenName":"John","Surname":"Doe","Enabled":true},
		{"SAMAccountName":"svc-backup","SID":"S-1-5-21-2","Enabled":false}
	]}`)
	got, err := parseADUsers(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []ADUser{
		{SAMAccountName: "jdoe", SID: "S-1-5-21-1", GivenName: "John", Surname: "Doe", Enabled: true},
		{SAMAccountName: "svc-backup", SID: "S-1-5-21-2"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := parseADUsers([]byte(`{not json`)); err == nil {
		t.Error("expected error on malformed JSON")
	}
}

func TestParseADUser(t *testing.T) {
	data := []byte(`{"SAMAccountName":"jdoe","SID":"S-1-5-21-1","DistinguishedName":"CN=John Doe,OU=Users,DC=corp,DC=example,DC=com","UserPrincipalName":"jdoe@corp.example.com","EmailAddress":"jdoe@example.com","GivenName":"John","Surname":"Doe","Enabled":true,"Realm":"corp.example.com"}`)
	got, err := parseADUser(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := ADUser{
		SAMAccountName:    "jdoe",
		SID:               "S-1-5-21-1",
		GivenName:         "John",
		Surname:           "Doe",
		DistinguishedName: "CN=John Doe,OU=Users,DC=corp,DC=example,DC=com",
		UserPrincipalName: "jdoe@corp.example.com",
		EmailAddress:      "jdoe@example.com",
		Enabled:           true,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := parseADUser([]byte(`{not json`)); err == nil {
		t.Error("expected error on malformed JSON")
	}
}

func TestParseADGroups(t *testing.T) {
	data := []byte(`{"Groups":[
		{"SAMAccountName":"Domain Users","SID":"S-1-5-21-513","GroupType":"Security","GroupScope":"Global"},
		{"SAMAccountName":"sales","SID":"S-1-5-21-1001","GroupType":"Distribution","GroupScope":"Universal"}
	]}`)
	got, err := parseADGroups(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []ADGroup{
		{SAMAccountName: "Domain Users", SID: "S-1-5-21-513", GroupType: "Security", GroupScope: "Global"},
		{SAMAccountName: "sales", SID: "S-1-5-21-1001", GroupType: "Distribution", GroupScope: "Universal"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := parseADGroups([]byte(`{not json`)); err == nil {
		t.Error("expected error on malformed JSON")
	}
}

func TestParseADGroup(t *testing.T) {
	data := []byte(`{"SAMAccountName":"sales","SID":"S-1-5-21-1001","DistinguishedName":"CN=sales,OU=Groups,DC=corp,DC=example,DC=com","GroupType":"Security","GroupScope":"Global","Realm":"corp.example.com"}`)
	got, err := parseADGroup(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := ADGroup{
		SAMAccountName:    "sales",
		SID:               "S-1-5-21-1001",
		GroupType:         "Security",
		GroupScope:        "Global",
		DistinguishedName: "CN=sales,OU=Groups,DC=corp,DC=example,DC=com",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := parseADGroup([]byte(`{not json`)); err == nil {
		t.Error("expected error on malformed JSON")
	}
}

func TestParseADGroupMembers(t *testing.T) {
	data := []byte(`{"Members":[
		{"SAMAccountName":"jdoe","SID":"S-1-5-21-1","MemberType":"USER"},
		{"SAMAccountName":"admins","SID":"S-1-5-21-2","MemberType":"GROUP"}
	]}`)
	got, err := parseADGroupMembers(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []ADGroupMember{
		{SAMAccountName: "jdoe", SID: "S-1-5-21-1", MemberType: "USER"},
		{SAMAccountName: "admins", SID: "S-1-5-21-2", MemberType: "GROUP"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := parseADGroupMembers([]byte(`{not json`)); err == nil {
		t.Error("expected error on malformed JSON")
	}
}

func TestADUserDisplayNameShowsState(t *testing.T) {
	if got := (ADUser{SAMAccountName: "a", Enabled: true}).DisplayName(); !reflect.DeepEqual(got[len(got)-7:], "enabled") {
		t.Errorf("enabled user display = %q", got)
	}
	if got := (ADUser{SAMAccountName: "a"}).DisplayName(); !reflect.DeepEqual(got[len(got)-8:], "disabled") {
		t.Errorf("disabled user display = %q", got)
	}
}
