//go:build windows

package platform

import (
	"os/user"

	"golang.org/x/sys/windows"
)

// hardenCredentialsFile replaces the file's DACL with a protected (non
// inherited) ACL granting full control only to the current user and the local
// SYSTEM account, removing inherited Everyone/Users access.
func hardenCredentialsFile(path string) error {
	return setProtectedDACL(path, windows.NO_INHERITANCE)
}

func hardenCredentialsDir(path string) error {
	return setProtectedDACL(path, windows.SUB_CONTAINERS_AND_OBJECTS_INHERIT)
}

func setProtectedDACL(path string, inheritance uint32) error {
	u, err := user.Current()
	if err != nil {
		return err
	}

	userSid, err := windows.StringToSid(u.Uid)
	if err != nil {
		return err
	}

	systemSid, err := windows.CreateWellKnownSid(windows.WinLocalSystemSid)
	if err != nil {
		return err
	}

	entries := []windows.EXPLICIT_ACCESS{
		{
			AccessPermissions: windows.GENERIC_ALL,
			AccessMode:        windows.GRANT_ACCESS,
			Inheritance:       inheritance,
			Trustee: windows.TRUSTEE{
				TrusteeForm:  windows.TRUSTEE_IS_SID,
				TrusteeType:  windows.TRUSTEE_IS_USER,
				TrusteeValue: windows.TrusteeValueFromSID(userSid),
			},
		},
		{
			AccessPermissions: windows.GENERIC_ALL,
			AccessMode:        windows.GRANT_ACCESS,
			Inheritance:       inheritance,
			Trustee: windows.TRUSTEE{
				TrusteeForm:  windows.TRUSTEE_IS_SID,
				TrusteeType:  windows.TRUSTEE_IS_USER,
				TrusteeValue: windows.TrusteeValueFromSID(systemSid),
			},
		},
	}

	acl, err := windows.ACLFromEntries(entries, nil)
	if err != nil {
		return err
	}

	return windows.SetNamedSecurityInfo(
		path,
		windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil,
		nil,
		acl,
		nil,
	)
}
