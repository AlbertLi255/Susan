//go:build windows

package wintray

import (
	"fmt"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	menuTestDLL       = windows.NewLazySystemDLL("user32.dll")
	pGetMenuItemCount = menuTestDLL.NewProc("GetMenuItemCount")
	pGetMenuItemInfo  = menuTestDLL.NewProc("GetMenuItemInfoW")
	pDestroyMenu      = menuTestDLL.NewProc("DestroyMenu")
)

type menuEntry struct {
	id    uint32
	text  string
	state uint32
	typ   uint32
}

type scriptedAuth struct {
	lifecycleApp
	name     string
	signedIn bool
}

func (a *scriptedAuth) AuthState() (string, bool) { return a.name, a.signedIn }

func newMenuTray(t *testing.T, app AppCallbacks) *winTray {
	t.Helper()
	menuHandle, _, err := pCreatePopupMenu.Call()
	if menuHandle == 0 {
		t.Fatalf("CreatePopupMenu: %v", err)
	}
	t.Cleanup(func() {
		pDestroyMenu.Call(menuHandle)
	})
	return &winTray{
		menus:        map[uint32]windows.Handle{0: windows.Handle(menuHandle)},
		menuOf:       make(map[uint32]windows.Handle),
		visibleItems: make(map[uint32][]uint32),
		app:          app,
	}
}

func menuEntries(t *testing.T, menu windows.Handle) []menuEntry {
	t.Helper()
	countRet, _, err := pGetMenuItemCount.Call(uintptr(menu))
	count := int32(countRet)
	if count < 0 {
		t.Fatalf("GetMenuItemCount: %v", err)
	}
	entries := make([]menuEntry, 0, count)
	for i := int32(0); i < count; i++ {
		buf := make([]uint16, 256)
		mi := menuItemInfo{
			Mask:     MIIM_FTYPE | MIIM_STRING | MIIM_ID | MIIM_STATE,
			TypeData: &buf[0],
			Cch:      uint32(len(buf)),
		}
		mi.Size = uint32(unsafe.Sizeof(mi))
		ret, _, callErr := pGetMenuItemInfo.Call(
			uintptr(menu),
			uintptr(i),
			1,
			uintptr(unsafe.Pointer(&mi)),
		)
		if ret == 0 {
			t.Fatalf("GetMenuItemInfo position %d: %v", i, callErr)
		}
		entries = append(entries, menuEntry{
			id:    mi.ID,
			text:  windows.UTF16ToString(buf),
			state: mi.State,
			typ:   mi.Type,
		})
	}
	return entries
}

func menuIDs(entries []menuEntry) []uint32 {
	ids := make([]uint32, len(entries))
	for i, entry := range entries {
		ids[i] = entry.id
	}
	return ids
}

func equalIDs(t *testing.T, entries []menuEntry, want []uint32) {
	t.Helper()
	got := menuIDs(entries)
	if len(got) != len(want) {
		t.Fatalf("menu ids = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("menu ids = %v, want %v", got, want)
		}
	}
}

func TestRefreshAuthMenuKeepsASingleAccountSection(t *testing.T) {
	auth := &scriptedAuth{}
	tray := newMenuTray(t, auth)
	if err := tray.initMenus(); err != nil {
		t.Fatalf("initMenus: %v", err)
	}

	signedOut := []uint32{
		openAppsMenuID,
		settingsUIMenuID,
		loginMenuID,
		accountSeparatorMenuID,
		diagLogsMenuID,
		diagSeparatorMenuID,
		quitMenuID,
	}
	// Opening the tray while signed out must not stack another "Sign in".
	for range 3 {
		tray.refreshAuthMenu()
	}
	entries := menuEntries(t, tray.menus[0])
	equalIDs(t, entries, signedOut)
	for _, entry := range entries {
		if entry.id == loginMenuID && entry.text != loginMenuTitle {
			t.Fatalf("login text = %q, want %q", entry.text, loginMenuTitle)
		}
	}

	auth.name = "tester01"
	auth.signedIn = true
	// The tray refreshes the account section on every click.
	for range 4 {
		tray.refreshAuthMenu()
	}

	signedIn := []uint32{
		openAppsMenuID,
		settingsUIMenuID,
		loggedInMenuID,
		logoutMenuID,
		accountSeparatorMenuID,
		diagLogsMenuID,
		diagSeparatorMenuID,
		quitMenuID,
	}
	entries = menuEntries(t, tray.menus[0])
	equalIDs(t, entries, signedIn)
	for _, entry := range entries {
		switch entry.id {
		case loggedInMenuID:
			want := fmt.Sprintf(loggedInMenuTitle, "tester01")
			if entry.text != want {
				t.Errorf("signed-in text = %q, want %q", entry.text, want)
			}
			if entry.state&MFS_DISABLED == 0 {
				t.Errorf("signed-in item state = %#x, want disabled", entry.state)
			}
		case logoutMenuID:
			if entry.text != logoutMenuTitle {
				t.Errorf("sign-out text = %q, want %q", entry.text, logoutMenuTitle)
			}
			if entry.state&MFS_DISABLED != 0 {
				t.Errorf("sign-out item state = %#x, want enabled", entry.state)
			}
		}
	}

	auth.name = "other"
	tray.refreshAuthMenu()
	entries = menuEntries(t, tray.menus[0])
	equalIDs(t, entries, signedIn)
	for _, entry := range entries {
		if entry.id == loggedInMenuID {
			want := fmt.Sprintf(loggedInMenuTitle, "other")
			if entry.text != want {
				t.Errorf("renamed signed-in text = %q, want %q", entry.text, want)
			}
		}
	}

	auth.signedIn = false
	for range 3 {
		tray.refreshAuthMenu()
	}
	entries = menuEntries(t, tray.menus[0])
	equalIDs(t, entries, signedOut)

	if err := tray.addSeparatorMenuItem(accountSeparatorMenuID, 0); err != nil {
		t.Fatalf("repeat separator: %v", err)
	}
	entries = menuEntries(t, tray.menus[0])
	equalIDs(t, entries, signedOut)
}
