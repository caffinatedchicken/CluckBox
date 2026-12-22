// Package winsys wraps the few Windows calls CLUCKBOX needs.
package winsys

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Build returns "major.minor.build.revision" and the edition name.
func Build() (build, edition string) {
	v := windows.RtlGetVersion()
	build = fmt.Sprintf("%d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return build, ""
	}
	defer k.Close()
	if ubr, _, err := k.GetIntegerValue("UBR"); err == nil {
		build += fmt.Sprintf(".%d", ubr)
	}
	edition, _, _ = k.GetStringValue("EditionID")
	return build, edition
}

// Wine reports whether this is Wine and not Windows.
func Wine() bool {
	return windows.NewLazySystemDLL("ntdll.dll").NewProc("wine_get_version").Find() == nil
}

// Elevated reports whether this process has administrator rights.
func Elevated() bool { return windows.GetCurrentProcessToken().IsElevated() }

// Processes returns every process ID with its lower-case file name.
func Processes() (map[uint32]string, error) {
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(h)
	out := map[uint32]string{}
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(h, &e); err == nil; err = windows.Process32Next(h, &e) {
		out[e.ProcessID] = strings.ToLower(windows.UTF16ToString(e.ExeFile[:]))
	}
	if err != windows.ERROR_NO_MORE_FILES {
		return nil, err
	}
	return out, nil
}

// UserSID returns the user in a process's token, read from outside.
func UserSID(pid uint32) (string, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", fmt.Errorf("open process: %w", err)
	}
	defer windows.CloseHandle(h)
	var t windows.Token
	if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY, &t); err != nil {
		return "", fmt.Errorf("open token: %w", err)
	}
	defer t.Close()
	u, err := t.GetTokenUser()
	if err != nil {
		return "", err
	}
	return u.User.Sid.String(), nil
}

// OwnSID returns the user running this program.
func OwnSID() (string, error) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	return u.User.Sid.String(), nil
}

// ImagePath returns the full path of a process's program.
func ImagePath(pid uint32) (string, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(h)
	return imagePath(h)
}

func imagePath(h windows.Handle) (string, error) {
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return "", err
	}
	return windows.UTF16ToString(buf[:n]), nil
}

// Below reports whether path lies inside dir (names compared without case).
func Below(path, dir string) bool {
	return strings.HasPrefix(strings.ToLower(path), strings.ToLower(strings.TrimSuffix(dir, `\`))+`\`)
}

// KillBelow ends a process, but only if its program lies inside dir. The
// check and the kill use the same handle, so a reused process number cannot
// hit another program.
func KillBelow(pid uint32, dir string) error {
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	p, err := imagePath(h)
	if err != nil {
		return err
	}
	if !Below(p, dir) {
		return fmt.Errorf("process %d does not belong to this test", pid)
	}
	if err := windows.TerminateProcess(h, 1); err != nil {
		return err
	}
	windows.WaitForSingleObject(h, 5000)
	return nil
}

// CheckSignature verifies a file's embedded Authenticode signature.
func CheckSignature(path string) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	fi := windows.WinTrustFileInfo{Size: uint32(unsafe.Sizeof(windows.WinTrustFileInfo{})), FilePath: p}
	d := windows.WinTrustData{
		Size:                            uint32(unsafe.Sizeof(windows.WinTrustData{})),
		UIChoice:                        windows.WTD_UI_NONE,
		RevocationChecks:                windows.WTD_REVOKE_NONE, // no network traffic
		UnionChoice:                     windows.WTD_CHOICE_FILE,
		StateAction:                     windows.WTD_STATEACTION_VERIFY,
		ProvFlags:                       windows.WTD_CACHE_ONLY_URL_RETRIEVAL,
		FileOrCatalogOrBlobOrSgnrOrCert: unsafe.Pointer(&fi),
	}
	err = windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &d)
	d.StateAction = windows.WTD_STATEACTION_CLOSE
	windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &d)
	return err
}

// FileVersion reads the first three parts of a file's version.
func FileVersion(path string) (v [3]uint16, err error) {
	n, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil {
		return v, err
	}
	b := make([]byte, n)
	if err := windows.GetFileVersionInfo(path, 0, n, unsafe.Pointer(&b[0])); err != nil {
		return v, err
	}
	var f *windows.VS_FIXEDFILEINFO
	l := uint32(unsafe.Sizeof(*f))
	if err := windows.VerQueryValue(unsafe.Pointer(&b[0]), `\`, unsafe.Pointer(&f), &l); err != nil {
		return v, err
	}
	return [3]uint16{uint16(f.FileVersionMS >> 16), uint16(f.FileVersionMS), uint16(f.FileVersionLS >> 16)}, nil
}

// ServiceImage returns the program path of a Windows service.
func ServiceImage(name string) (string, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+name, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer k.Close()
	s, _, err := k.GetStringValue("ImagePath")
	if err != nil {
		return "", err
	}
	s = strings.TrimPrefix(strings.TrimSpace(s), `\??\`)
	if strings.HasPrefix(s, `"`) {
		s, _, _ = strings.Cut(s[1:], `"`)
	} else if i := strings.Index(strings.ToLower(s), ".exe"); i >= 0 {
		s = s[:i+4]
	}
	return s, nil
}

// LoadedHive reports whether HKEY_USERS has a hive whose name contains part.
func LoadedHive(part string) (bool, error) {
	k, err := registry.OpenKey(registry.USERS, "", registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return false, err
	}
	defer k.Close()
	names, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return false, err
	}
	for _, n := range names {
		if strings.Contains(strings.ToLower(n), strings.ToLower(part)) {
			return true, nil
		}
	}
	return false, nil
}
