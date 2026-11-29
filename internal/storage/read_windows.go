// Copyright 2026 eiji ikemura
// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"errors"
	"golang.org/x/sys/windows"
	"os"
)

func openRegular(path string) (*os.File, error) {
	if e := regularBeforeOpen(path); e != nil {
		return nil, e
	}
	p, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return nil, e
	}
	h, e := windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if e != nil {
		return nil, e
	}
	var info windows.ByHandleFileInformation
	typ, typeErr := windows.GetFileType(h)
	if e = windows.GetFileInformationByHandle(h, &info); e != nil || typeErr != nil || typ != windows.FILE_TYPE_DISK || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		windows.CloseHandle(h)
		return nil, errors.New("input_invalid")
	}
	return os.NewFile(uintptr(h), path), nil
}
