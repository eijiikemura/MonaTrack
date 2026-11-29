// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package config

import (
	"errors"
	"golang.org/x/sys/windows"
	"os"
	"unsafe"
)

func secureFile(f *os.File, _ string) error {
	sd, e := windows.GetSecurityInfo(windows.Handle(f.Fd()), windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.OWNER_SECURITY_INFORMATION)
	if e != nil {
		return e
	}
	acl, _, e := sd.DACL()
	if e != nil || acl == nil {
		return errors.New("secret_unavailable")
	}
	token := windows.GetCurrentProcessToken()
	user, e := token.GetTokenUser()
	if e != nil {
		return e
	}
	owner, _, e := sd.Owner()
	if e != nil || !owner.Equals(user.User.Sid) {
		return errors.New("secret_unavailable")
	}
	admin, _ := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	system, _ := windows.CreateWellKnownSid(windows.WinLocalSystemSid)
	for index := uint32(0); index < uint32(acl.AceCount); index++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if e = windows.GetAce(acl, index, &ace); e != nil {
			return e
		}
		if ace.Header.AceFlags&windows.INHERIT_ONLY_ACE != 0 {
			continue
		}
		if ace.Header.AceType == windows.ACCESS_ALLOWED_ACE_TYPE {
			sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
			if !sid.Equals(user.User.Sid) && !sid.Equals(admin) && !sid.Equals(system) {
				return errors.New("secret_unavailable")
			}
		} else if ace.Header.AceType != windows.ACCESS_DENIED_ACE_TYPE {
			return errors.New("secret_unavailable")
		}
	}
	return nil
}
