package main

import "github.com/charmbracelet/bubbles/key"

type uiKeyMap struct {
	NextFocus         key.Binding
	PrevFocus         key.Binding
	Send              key.Binding
	Cancel            key.Binding
	Quit              key.Binding
	MethodNav         key.Binding
	HeaderRowNav      key.Binding
	HeaderFieldSwitch key.Binding
	AddHeader         key.Binding
	DeleteHeader      key.Binding
	ResponseNav       key.Binding
	ResponseTab       key.Binding
	ToggleWrap        key.Binding
	CopyResponse      key.Binding
	FormatJSON        key.Binding
	PasteCurl         key.Binding
	ExportCurl        key.Binding
	HistoryNav        key.Binding
	ApplyHistory      key.Binding
	DeleteHistory     key.Binding
}

func newUIKeyMap() uiKeyMap {
	return uiKeyMap{
		NextFocus:         key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "focus")),
		PrevFocus:         key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "back")),
		Send:              key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "send")),
		Cancel:            key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
		Quit:              key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
		MethodNav:         key.NewBinding(key.WithKeys("left", "right", "h", "l"), key.WithHelp("←/→", "method")),
		HeaderRowNav:      key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑/↓", "row")),
		HeaderFieldSwitch: key.NewBinding(key.WithKeys("alt+left", "alt+right"), key.WithHelp("←/→", "key/value")),
		AddHeader:         key.NewBinding(key.WithKeys("ctrl+n"), key.WithHelp("ctrl+n", "add header")),
		DeleteHeader:      key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d", "drop header")),
		ResponseNav:       key.NewBinding(key.WithKeys("up", "down", "pgup", "pgdown", "home", "end"), key.WithHelp("pgup/dn", "scroll")),
		ResponseTab:       key.NewBinding(key.WithKeys("left", "right", "h", "l", "1", "2", "3"), key.WithHelp("←/→", "tab")),
		ToggleWrap:        key.NewBinding(key.WithKeys("w"), key.WithHelp("w", "wrap")),
		CopyResponse:      key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "copy")),
		FormatJSON:        key.NewBinding(key.WithKeys("ctrl+p"), key.WithHelp("ctrl+p", "format json")),
		PasteCurl:         key.NewBinding(key.WithKeys("paste cURL"), key.WithHelp("paste cURL", "import")),
		ExportCurl:        key.NewBinding(key.WithKeys("ctrl+e"), key.WithHelp("ctrl+e", "export cURL")),
		HistoryNav:        key.NewBinding(key.WithKeys("up", "down", "j", "k"), key.WithHelp("↑/↓", "history")),
		ApplyHistory:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "load history")),
		DeleteHistory:     key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d", "drop history")),
	}
}
