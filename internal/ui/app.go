package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"sshm/internal/ghostty"
	"sshm/internal/keychain"
	"sshm/internal/sshconfig"
	"sshm/internal/sshkey"
)

type viewState int

const (
	listView viewState = iota
	formView
	keygenFormView
	keygenProgressView
	confirmView
)

type authMode string

const (
	authPassword authMode = "password"
	authKey      authMode = "key"
)

type keySource int

const (
	keyExisting keySource = iota
	keyCreate
)

type formField int

const (
	fieldHost formField = iota
	fieldHostName
	fieldUser
	fieldPort
	fieldAuthMode
	fieldPassword
	fieldKeySource
	fieldIdentityFile
	fieldKeygenType
	fieldKeygenName
	fieldKeygenPassphrase
)

// App is the top-level Bubble Tea model.
type App struct {
	state       viewState
	hosts       []sshconfig.HostEntry
	cursor      int
	filtered    []int // indices into hosts
	searchQuery string
	searching   bool

	// Form state
	formMode      string // "add" or "edit"
	editIndex     int    // index of host being edited
	formFields    []textinput.Model
	formFocus     formField
	formAuthMode  authMode
	formKeySource keySource

	// Keygen state
	keygenType       string // "ed25519" or "rsa"
	keygenName       textinput.Model
	keygenPassphrase textinput.Model
	keygenFocus      int // 0=type, 1=name, 2=passphrase
	keygenResult     *sshkey.KeyGenResult
	keygenDeployed   bool
	keygenError      string
	keygenHost       sshconfig.HostEntry // the host entry being created

	// Confirm state
	confirmAction string

	width  int
	height int
	err    string
}

// NewApp creates a new App model.
func NewApp() App {
	hosts, _, err := sshconfig.LoadConfig()
	if err != nil {
		hosts = []sshconfig.HostEntry{}
	}

	filtered := make([]int, len(hosts))
	for i := range hosts {
		filtered[i] = i
	}

	app := App{
		state:         listView,
		hosts:         hosts,
		filtered:      filtered,
		formAuthMode:  authPassword,
		formKeySource: keyExisting,
		keygenType:    "ed25519",
	}

	return app
}

func (a *App) initForm() {
	a.formFields = make([]textinput.Model, 4)
	for i := range a.formFields {
		a.formFields[i] = textinput.New()
		a.formFields[i].CharLimit = 256
	}

	a.formFields[fieldHost].Placeholder = "my-server"
	a.formFields[fieldHost].Focus()
	a.formFields[fieldHostName].Placeholder = "192.168.1.100"
	a.formFields[fieldUser].Placeholder = "root"
	a.formFields[fieldPort].Placeholder = "22"
	a.formFields[fieldPort].SetValue("22")

	a.formFocus = fieldHost
	a.formAuthMode = authPassword
	a.formKeySource = keyExisting
	a.err = ""

	// Pre-create password field since authPassword is the default
	a.addPasswordField()
}

func (a *App) initFormForEdit(idx int) {
	a.initForm()
	a.formMode = "edit"
	a.editIndex = idx
	host := a.hosts[idx]

	a.formFields[fieldHost].SetValue(host.Alias)
	a.formFields[fieldHostName].SetValue(host.HostName)
	a.formFields[fieldUser].SetValue(host.User)
	a.formFields[fieldPort].SetValue(host.Port)

	if host.AuthMode == "key" {
		a.formAuthMode = authKey
		a.formKeySource = keyExisting
		// Add identity file field
		a.addIdentityFileField()
		home, _ := a.homeDir()
		displayPath := host.IdentityFile
		if strings.HasPrefix(displayPath, home) {
			displayPath = "~" + displayPath[len(home):]
		}
		a.formFields[fieldIdentityFile-fieldHost].SetValue(displayPath)
	} else {
		a.formAuthMode = authPassword
	}
}

func (a *App) homeDir() (string, error) {
	return os.UserHomeDir()
}

func (a *App) addIdentityFileField() {
	if len(a.formFields) <= int(fieldIdentityFile-fieldHost) {
		for len(a.formFields) <= int(fieldIdentityFile-fieldHost) {
			ti := textinput.New()
			ti.CharLimit = 256
			a.formFields = append(a.formFields, ti)
		}
	}
	a.formFields[fieldIdentityFile-fieldHost].Placeholder = "~/.ssh/id_ed25519"
}

func (a *App) addPasswordField() {
	if len(a.formFields) <= int(fieldPassword-fieldHost) {
		for len(a.formFields) <= int(fieldPassword-fieldHost) {
			ti := textinput.New()
			ti.CharLimit = 256
			a.formFields = append(a.formFields, ti)
		}
	}
	a.formFields[fieldPassword-fieldHost].EchoMode = textinput.EchoPassword
	a.formFields[fieldPassword-fieldHost].EchoCharacter = '•'
	a.formFields[fieldPassword-fieldHost].Placeholder = "password"
}

func (a *App) initKeygen() {
	a.keygenName = textinput.New()
	a.keygenName.CharLimit = 64
	a.keygenName.Placeholder = "my-server_key"
	a.keygenName.Focus()

	a.keygenPassphrase = textinput.New()
	a.keygenPassphrase.CharLimit = 256
	a.keygenPassphrase.EchoMode = textinput.EchoPassword
	a.keygenPassphrase.EchoCharacter = '•'
	a.keygenPassphrase.Placeholder = "(optional, leave empty)"

	a.keygenFocus = 0
	a.keygenType = "ed25519"
	a.keygenResult = nil
	a.keygenDeployed = false
	a.keygenError = ""
}

func (a App) Init() tea.Cmd {
	return textinput.Blink
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		return a, nil

	case tea.KeyMsg:
		switch a.state {
		case listView:
			return a.updateList(msg)
		case formView:
			return a.updateForm(msg)
		case keygenFormView:
			return a.updateKeygenForm(msg)
		case keygenProgressView:
			return a.updateKeygenProgress(msg)
		case confirmView:
			return a.updateConfirm(msg)
		}
	}

	return a, nil
}

func (a App) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Quit):
		return a, tea.Quit

	case key.Matches(msg, keys.Search):
		a.searching = true
		a.searchQuery = ""
		a.filterHosts()
		return a, nil

	case msg.String() == "esc":
		if a.searching {
			a.searching = false
			a.searchQuery = ""
			a.filterHosts()
		}
		return a, nil

	case a.searching:
		if msg.String() == "enter" {
			a.searching = false
			return a, nil
		}
		if msg.String() == "backspace" {
			if len(a.searchQuery) > 0 {
				a.searchQuery = a.searchQuery[:len(a.searchQuery)-1]
			}
		} else if len(msg.String()) == 1 {
			a.searchQuery += msg.String()
		}
		a.filterHosts()
		return a, nil

	case key.Matches(msg, keys.Up):
		if a.cursor > 0 {
			a.cursor--
		}
		return a, nil

	case key.Matches(msg, keys.Down):
		if a.cursor < len(a.filtered)-1 {
			a.cursor++
		}
		return a, nil

	case key.Matches(msg, keys.Connect):
		if len(a.filtered) == 0 {
			return a, nil
		}
		host := a.hosts[a.filtered[a.cursor]]
		err := ghostty.ConnectNewWindow(host.Alias, host.AuthMode)
		if err != nil {
			a.err = fmt.Sprintf("connect error: %v", err)
		}
		return a, nil

	case key.Matches(msg, keys.ConnectInline):
		if len(a.filtered) == 0 {
			return a, nil
		}
		host := a.hosts[a.filtered[a.cursor]]
		err := ghostty.ConnectCurrentTerminal(host.Alias, host.AuthMode)
		if err != nil {
			a.err = fmt.Sprintf("connect error: %v", err)
		}
		return a, nil

	case key.Matches(msg, keys.Add):
		a.state = formView
		a.formMode = "add"
		a.initForm()
		return a, textinput.Blink

	case key.Matches(msg, keys.Edit):
		if len(a.filtered) == 0 {
			return a, nil
		}
		a.state = formView
		a.initFormForEdit(a.filtered[a.cursor])
		return a, textinput.Blink

	case key.Matches(msg, keys.Delete):
		if len(a.filtered) == 0 {
			return a, nil
		}
		a.state = confirmView
		a.confirmAction = "delete"
		return a, nil
	}

	return a, nil
}

func (a App) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Quit):
		return a, tea.Quit

	case key.Matches(msg, keys.Back):
		a.state = listView
		return a, nil

	case key.Matches(msg, keys.Tab):
		a.nextFormField()
		return a, nil

	case msg.String() == "enter":
		return a.saveForm()
	}

	// Handle auth mode toggle with left/right
	if a.formFocus == fieldAuthMode {
		if msg.String() == "left" || msg.String() == "right" {
			if a.formAuthMode == authPassword {
				a.formAuthMode = authKey
			} else {
				a.formAuthMode = authPassword
				a.addPasswordField()
			}
			return a, nil
		}
	}

	// Handle key source toggle
	if a.formFocus == fieldKeySource && a.formAuthMode == authKey {
		if msg.String() == "left" || msg.String() == "right" {
			if a.formKeySource == keyExisting {
				a.formKeySource = keyCreate
			} else {
				a.formKeySource = keyExisting
				a.addIdentityFileField()
			}
			return a, nil
		}
	}

	// If we're on the key source field and press enter with "create" selected, go to keygen
	if a.formFocus == fieldKeySource && a.formAuthMode == authKey && a.formKeySource == keyCreate {
		if msg.String() == "enter" {
			a.keygenHost = a.buildHostEntry()
			a.state = keygenFormView
			a.initKeygen()
			return a, textinput.Blink
		}
	}

	// Update focused text input
	var cmd tea.Cmd
	if int(a.formFocus) < len(a.formFields) {
		a.formFields[a.formFocus], cmd = a.formFields[a.formFocus].Update(msg)
	}
	return a, cmd
}

func (a *App) nextFormField() {
	// Navigable text fields depend on auth mode and key source
	type navField struct {
		index int // index into formFields slice
		id    formField
	}

	var fields []navField
	fields = append(fields,
		navField{0, fieldHost},
		navField{1, fieldHostName},
		navField{2, fieldUser},
		navField{3, fieldPort},
	)

	if a.formAuthMode == authPassword {
		pwIdx := int(fieldPassword - fieldHost)
		if pwIdx < len(a.formFields) {
			fields = append(fields, navField{pwIdx, fieldPassword})
		}
	} else if a.formKeySource == keyExisting {
		kfIdx := int(fieldIdentityFile - fieldHost)
		if kfIdx < len(a.formFields) {
			fields = append(fields, navField{kfIdx, fieldIdentityFile})
		}
	}

	// Find current and advance
	for i, f := range fields {
		if f.id == a.formFocus {
			next := fields[(i+1)%len(fields)]
			a.formFocus = next.id
			// Update text input focus
			for j := range a.formFields {
				a.formFields[j].Blur()
			}
			if next.index < len(a.formFields) {
				a.formFields[next.index].Focus()
			}
			return
		}
	}

	// Fallback: focus first field
	a.formFocus = fieldHost
	for j := range a.formFields {
		a.formFields[j].Blur()
	}
	a.formFields[0].Focus()
}

func (a App) buildHostEntry() sshconfig.HostEntry {
	entry := sshconfig.HostEntry{
		Alias:    a.formFields[fieldHost].Value(),
		HostName: a.formFields[fieldHostName].Value(),
		User:     a.formFields[fieldUser].Value(),
		Port:     a.formFields[fieldPort].Value(),
	}

	if a.formAuthMode == authKey {
		if a.formKeySource == keyExisting && len(a.formFields) > int(fieldIdentityFile-fieldHost) {
			entry.IdentityFile = a.formFields[fieldIdentityFile-fieldHost].Value()
		}
		entry.AuthMode = "key"
	} else {
		entry.AuthMode = "password"
	}

	if entry.Port == "" {
		entry.Port = "22"
	}

	return entry
}

func (a App) saveForm() (tea.Model, tea.Cmd) {
	entry := a.buildHostEntry()

	if entry.Alias == "" {
		a.err = "Host name is required"
		return a, nil
	}
	if entry.HostName == "" {
		a.err = "HostName is required"
		return a, nil
	}

	var err error
	if a.formMode == "add" {
		err = sshconfig.AddHost(entry)
	} else {
		oldAlias := a.hosts[a.editIndex].Alias
		err = sshconfig.UpdateHost(oldAlias, entry)
	}

	if err != nil {
		a.err = fmt.Sprintf("save error: %v", err)
		return a, nil
	}

	// Save password to keychain if password mode
	if a.formAuthMode == authPassword && len(a.formFields) > int(fieldPassword-fieldHost) {
		password := a.formFields[fieldPassword-fieldHost].Value()
		if password != "" {
			if err := keychain.SetPassword(entry.Alias, password); err != nil {
				a.err = fmt.Sprintf("keychain error: %v", err)
			}
		}
	}

	// Reload hosts
	a.reloadHosts()
	a.state = listView
	return a, nil
}

func (a *App) reloadHosts() {
	hosts, _, err := sshconfig.LoadConfig()
	if err != nil {
		hosts = []sshconfig.HostEntry{}
	}
	a.hosts = hosts
	a.filterHosts()
}

func (a *App) filterHosts() {
	if a.searchQuery == "" {
		a.filtered = make([]int, len(a.hosts))
		for i := range a.hosts {
			a.filtered[i] = i
		}
	} else {
		a.filtered = nil
		q := strings.ToLower(a.searchQuery)
		for i, h := range a.hosts {
			if strings.Contains(strings.ToLower(h.Alias), q) ||
				strings.Contains(strings.ToLower(h.HostName), q) ||
				strings.Contains(strings.ToLower(h.User), q) {
				a.filtered = append(a.filtered, i)
			}
		}
	}
	if a.cursor >= len(a.filtered) {
		a.cursor = max(0, len(a.filtered)-1)
	}
}

func (a App) updateKeygenForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Quit):
		return a, tea.Quit

	case key.Matches(msg, keys.Back):
		a.state = formView
		return a, nil

	case key.Matches(msg, keys.Tab):
		a.keygenFocus++
		if a.keygenFocus > 2 {
			a.keygenFocus = 0
		}
		a.keygenName.Blur()
		a.keygenPassphrase.Blur()
		switch a.keygenFocus {
		case 0:
			a.keygenType = "ed25519" // reset
		case 1:
			a.keygenName.Focus()
		case 2:
			a.keygenPassphrase.Focus()
		}
		return a, textinput.Blink

	case msg.String() == "enter":
		if a.keygenFocus == 0 {
			// Toggle type
			if a.keygenType == "ed25519" {
				a.keygenType = "rsa"
			} else {
				a.keygenType = "ed25519"
			}
			return a, nil
		}
		// Generate key
		name := a.keygenName.Value()
		if name == "" {
			a.err = "Key name is required"
			return a, nil
		}
		a.state = keygenProgressView
		return a, a.doKeygen(name, a.keygenPassphrase.Value())
	}

	// Update focused input
	var cmd tea.Cmd
	switch a.keygenFocus {
	case 1:
		a.keygenName, cmd = a.keygenName.Update(msg)
	case 2:
		a.keygenPassphrase, cmd = a.keygenPassphrase.Update(msg)
	}
	return a, cmd
}

type keygenDoneMsg struct {
	result *sshkey.KeyGenResult
	err    error
}

type deployDoneMsg struct {
	success bool
	err     error
}

func (a App) doKeygen(name, passphrase string) tea.Cmd {
	return func() tea.Msg {
		result, err := sshkey.GenerateKey(a.keygenType, name, passphrase)
		if err != nil {
			return keygenDoneMsg{nil, err}
		}
		return keygenDoneMsg{result, nil}
	}
}

func (a App) doDeploy() tea.Cmd {
	return func() tea.Msg {
		if a.keygenResult == nil {
			return deployDoneMsg{false, fmt.Errorf("no key generated")}
		}
		host := a.keygenHost
		err := sshkey.DeployKey(a.keygenResult.PublicKeyPath, host.User, host.HostName, host.Port)
		if err != nil {
			return deployDoneMsg{false, err}
		}
		return deployDoneMsg{true, nil}
	}
}

func (a App) updateKeygenProgress(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(m, keys.Quit) {
			return a, tea.Quit
		}
		if m.String() == "enter" && a.keygenResult != nil {
			// Save the host with the generated key
			entry := a.keygenHost
			entry.IdentityFile = a.keygenResult.PrivateKeyPath
			entry.AuthMode = "key"

			var err error
			if a.formMode == "add" {
				err = sshconfig.AddHost(entry)
			} else {
				oldAlias := a.hosts[a.editIndex].Alias
				err = sshconfig.UpdateHost(oldAlias, entry)
			}
			if err != nil {
				a.err = fmt.Sprintf("save error: %v", err)
			}
			a.reloadHosts()
			a.state = listView
			return a, nil
		}
		if m.String() == "enter" && a.keygenError != "" {
			a.state = keygenFormView
			return a, nil
		}

	case keygenDoneMsg:
		if m.err != nil {
			a.keygenError = m.err.Error()
			return a, nil
		}
		a.keygenResult = m.result
		// Try to deploy
		return a, a.doDeploy()

	case deployDoneMsg:
		if m.err != nil {
			a.keygenError = fmt.Sprintf("Auto-deploy failed: %v\nManual command: %s",
				m.err,
				sshkey.DeployCommand(a.keygenResult.PublicKeyPath, a.keygenHost.User, a.keygenHost.HostName, a.keygenHost.Port))
		} else {
			a.keygenDeployed = true
		}
		return a, nil
	}

	return a, nil
}

func (a App) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Confirm):
		if a.confirmAction == "delete" && len(a.filtered) > 0 {
			idx := a.filtered[a.cursor]
			host := a.hosts[idx]

			// Remove from SSH config
			if err := sshconfig.RemoveHost(host.Alias); err != nil {
				a.err = fmt.Sprintf("delete error: %v", err)
			}

			// Remove from keychain
			_ = keychain.DeletePassword(host.Alias)

			a.reloadHosts()
		}
		a.state = listView
		return a, nil

	case key.Matches(msg, keys.Back):
		a.state = listView
		return a, nil
	}

	return a, nil
}

func (a App) View() string {
	switch a.state {
	case listView:
		return a.viewList()
	case formView:
		return a.viewForm()
	case keygenFormView:
		return a.viewKeygenForm()
	case keygenProgressView:
		return a.viewKeygenProgress()
	case confirmView:
		return a.viewConfirm()
	}
	return ""
}

func (a App) viewList() string {
	var b strings.Builder

	// Title
	title := titleStyle.Width(a.width).Render(" sshm — SSH Config Manager")
	b.WriteString(title)
	b.WriteString("\n")

	// Search bar
	if a.searching {
		b.WriteString(searchStyle.Render(fmt.Sprintf(" 🔍 > %s", a.searchQuery)))
		b.WriteString("\n")
		b.WriteString(strings.Repeat("─", a.width))
		b.WriteString("\n")
	} else if a.searchQuery != "" {
		b.WriteString(searchStyle.Render(fmt.Sprintf(" 🔍 > %s (esc to clear)", a.searchQuery)))
		b.WriteString("\n")
		b.WriteString(strings.Repeat("─", a.width))
		b.WriteString("\n")
	}

	// Host list
	if len(a.filtered) == 0 {
		b.WriteString("\n  ")
		if a.searchQuery != "" {
			b.WriteString(detailStyle.Render("No matching hosts found."))
		} else {
			b.WriteString(detailStyle.Render("No SSH hosts configured. Press 'a' to add one."))
		}
		b.WriteString("\n")
	} else {
		for i, idx := range a.filtered {
			host := a.hosts[idx]
			cursor := "  "
			style := itemStyle

			if i == a.cursor {
				cursor = "▸ "
				style = selectedItemStyle
			}

			// Auth mode indicator
			authIcon := "🔑"
			if host.AuthMode == "password" {
				authIcon = "🔒"
			}

			detail := ""
			if host.User != "" {
				detail = fmt.Sprintf("%s@%s:%s", host.User, host.HostName, host.Port)
			} else {
				detail = fmt.Sprintf("%s:%s", host.HostName, host.Port)
			}

			line := fmt.Sprintf("%s%s %s  %s", cursor, authIcon, host.Alias, detailStyle.Render(detail))
			b.WriteString(style.Render(line))
			b.WriteString("\n")
		}
	}

	// Error message
	if a.err != "" {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render(fmt.Sprintf("  ✗ %s", a.err)))
		b.WriteString("\n")
	}

	// Status bar
	b.WriteString("\n")
	statusLeft := fmt.Sprintf(" %s:connect %s:inline %s:add %s:edit %s:delete %s:search %s:quit",
		keyStyle.Render("↵"), keyStyle.Render("S+↵"), keyStyle.Render("a"),
		keyStyle.Render("e"), keyStyle.Render("d"), keyStyle.Render("/"), keyStyle.Render("q"))
	statusRight := fmt.Sprintf("%d/%d ", a.cursor+1, len(a.filtered))
	padding := a.width - lipgloss.Width(statusLeft) - lipgloss.Width(statusRight)
	if padding < 0 {
		padding = 0
	}
	statusBar := statusBarStyle.Width(a.width).Render(statusLeft + strings.Repeat(" ", padding) + statusRight)
	b.WriteString(statusBar)

	return b.String()
}

func (a App) viewForm() string {
	var b strings.Builder

	title := "Add SSH Host"
	if a.formMode == "edit" {
		title = "Edit SSH Host"
	}
	b.WriteString(formTitleStyle.Render(title))
	b.WriteString("\n\n")

	// Basic fields
	fields := []struct {
		label string
		value string
		field formField
	}{
		{"Host", a.formFields[fieldHost].View(), fieldHost},
		{"HostName", a.formFields[fieldHostName].View(), fieldHostName},
		{"User", a.formFields[fieldUser].View(), fieldUser},
		{"Port", a.formFields[fieldPort].View(), fieldPort},
	}

	for _, f := range fields {
		b.WriteString(labelStyle.Render(f.label + ":"))
		b.WriteString(" ")
		b.WriteString(f.value)
		b.WriteString("\n")
	}

	b.WriteString("\n")

	// Auth mode selector
	b.WriteString(labelStyle.Render("Auth:"))
	if a.formAuthMode == authPassword {
		b.WriteString(radioSelectedStyle.Render(" ◉ Password "))
		b.WriteString(radioStyle.Render("○ Key"))
	} else {
		b.WriteString(radioStyle.Render(" ○ Password "))
		b.WriteString(radioSelectedStyle.Render("◉ Key"))
	}
	b.WriteString("\n\n")

	// Auth-specific fields
	if a.formAuthMode == authPassword {
		b.WriteString(labelStyle.Render("Password:"))
		b.WriteString(" ")
		if len(a.formFields) > int(fieldPassword-fieldHost) {
			b.WriteString(a.formFields[fieldPassword-fieldHost].View())
		}
		b.WriteString("\n")
		b.WriteString(helpStyle.Render("  (stored in macOS Keychain)"))
		b.WriteString("\n")
	} else {
		// Key source selector
		b.WriteString(labelStyle.Render("Key source:"))
		if a.formKeySource == keyExisting {
			b.WriteString(radioSelectedStyle.Render(" ◉ Existing "))
			b.WriteString(radioStyle.Render("○ Create new"))
		} else {
			b.WriteString(radioStyle.Render(" ○ Existing "))
			b.WriteString(radioSelectedStyle.Render("◉ Create new"))
		}
		b.WriteString("\n\n")

		if a.formKeySource == keyExisting {
			b.WriteString(labelStyle.Render("IdentityFile:"))
			b.WriteString(" ")
			if len(a.formFields) > int(fieldIdentityFile-fieldHost) {
				b.WriteString(a.formFields[fieldIdentityFile-fieldHost].View())
			}
			b.WriteString("\n")
		} else {
			b.WriteString(helpStyle.Render("  Press Enter to create a new SSH key"))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("  Tab: next field  ↵: save  Esc: back"))

	return b.String()
}

func (a App) viewKeygenForm() string {
	var b strings.Builder

	b.WriteString(formTitleStyle.Render("Create New SSH Key"))
	b.WriteString("\n\n")

	// Key type
	b.WriteString(labelStyle.Render("Type:"))
	if a.keygenType == "ed25519" {
		b.WriteString(radioSelectedStyle.Render(" ◉ ed25519 (recommended) "))
		b.WriteString(radioStyle.Render("○ rsa"))
	} else {
		b.WriteString(radioStyle.Render(" ○ ed25519 "))
		b.WriteString(radioSelectedStyle.Render("◉ rsa"))
	}
	b.WriteString("\n\n")

	// Key name
	b.WriteString(labelStyle.Render("Name:"))
	b.WriteString(" ")
	b.WriteString(a.keygenName.View())
	b.WriteString(helpStyle.Render("  → ~/.ssh/<name>"))
	b.WriteString("\n\n")

	// Passphrase
	b.WriteString(labelStyle.Render("Passphrase:"))
	b.WriteString(" ")
	b.WriteString(a.keygenPassphrase.View())
	b.WriteString(helpStyle.Render("  (optional)"))
	b.WriteString("\n\n")

	b.WriteString(helpStyle.Render("  Tab: next  ↵: generate  Esc: back"))

	return b.String()
}

func (a App) viewKeygenProgress() string {
	var b strings.Builder

	b.WriteString(formTitleStyle.Render("Generate SSH Key"))
	b.WriteString("\n\n")

	if a.keygenResult != nil {
		b.WriteString(stepDoneStyle.Render("  ✓ Generated " + a.keygenType + " key: " + a.keygenResult.PrivateKeyPath))
		b.WriteString("\n")
		b.WriteString(stepDoneStyle.Render("  ✓ Public key: " + a.keygenResult.PublicKeyPath))
		b.WriteString("\n\n")

		if a.keygenDeployed {
			b.WriteString(stepDoneStyle.Render("  ✓ Public key deployed to server"))
			b.WriteString("\n\n")
			b.WriteString(helpStyle.Render("  Press Enter to save and return"))
		} else if a.keygenError != "" {
			b.WriteString(stepErrorStyle.Render("  ✗ "+a.keygenError))
			b.WriteString("\n\n")
			b.WriteString(helpStyle.Render("  Press Enter to save (manual deploy later)"))
		} else {
			b.WriteString(stepActiveStyle.Render("  ⟳ Deploying public key..."))
			b.WriteString("\n")
			b.WriteString(helpStyle.Render("  (enter server password if prompted)"))
		}
	} else if a.keygenError != "" {
		b.WriteString(stepErrorStyle.Render("  ✗ Error: "+a.keygenError))
		b.WriteString("\n\n")
		b.WriteString(helpStyle.Render("  Press Enter to go back"))
	} else {
		b.WriteString(stepActiveStyle.Render("  ⟳ Generating key..."))
		b.WriteString("\n")
	}

	return b.String()
}

func (a App) viewConfirm() string {
	var b strings.Builder

	if a.confirmAction == "delete" && len(a.filtered) > 0 {
		host := a.hosts[a.filtered[a.cursor]]
		b.WriteString(confirmStyle.Render(
			fmt.Sprintf("Delete host '%s'?\n\nThis will remove it from ~/.ssh/config\nand delete stored password from Keychain.\n\ny: confirm  esc: cancel", host.Alias)))
	}

	return b.String()
}

