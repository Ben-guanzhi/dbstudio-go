package persona

// Shortcut is one line of the keyboard-shortcut sheet: which group it lives
// under, what it does, and the keys that do it. Pure data, no mygo types.
type Shortcut struct {
	Group  string
	Action string
	Keys   string
}

// WorkbenchShortcuts are the shortcuts NOT declared in a menu: editor and
// workbench gestures handled directly by the view. They are listed separately
// so the cheat sheet does not hide the keys a user cannot discover from a menu.
var WorkbenchShortcuts = []Shortcut{
	// Cmd+Enter (execute) is deliberately absent: the Run Query menu item
	// already declares it, and a key declared twice only fires once.
	{Group: "Workbench", Action: "New console", Keys: "CmdOrCtrl+T"},
	{Group: "Workbench", Action: "Close console", Keys: "CmdOrCtrl+Shift+W"},
	{Group: "Workbench", Action: "Next console", Keys: "CmdOrCtrl+Tab"},
	{Group: "Workbench", Action: "Undo working-copy edit", Keys: "CmdOrCtrl+Z"},
	{Group: "Workbench", Action: "Exit edit mode", Keys: "Escape"},
	{Group: "Workbench", Action: "Refresh result", Keys: "F5"},
	{Group: "Workbench", Action: "Fullscreen", Keys: "F11"},
	{Group: "Workbench", Action: "Previous page", Keys: "Alt+Left"},
	{Group: "Workbench", Action: "Next page", Keys: "Alt+Right"},
}
