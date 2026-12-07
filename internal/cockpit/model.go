package cockpit

import (
	"context"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// Config composes a Model. Context must never be cancelled by an interrupt
// meant for a command in the foreground (R-04).
type Config struct {
	Context context.Context
	Source  Source
	Runner  Runner
	Now     func() time.Time
	// Version is drawn on the bottom line; ASCII asks for plain borders
	// and markers. internal/app sets both, since the cockpit reads no
	// environment (R-04, R-08).
	Version string
	ASCII   bool
	// Update delivers at most one newer release version, then is closed;
	// nil when internal/app found the notice ineligible (F019-FR-017). The
	// cockpit waits on it without polling and never looks it up itself.
	Update <-chan string
}

// areaID is one area of 012 (F012-FR-004). The panels present the areas
// (F018-FR-009); Help is the ? overlay only (F018 A2).
type areaID int

const (
	dashboardArea areaID = iota
	featuresArea
	environmentArea
	agentsArea
	repositoryArea
	advisorArea
	areaCount
)

var areaNames = [areaCount]string{"Dashboard", "Features", "Environment", "Agents", "Repository", "Advisor"}

// mode is the interaction state (data-model.md). "too small" is not a mode:
// it overlays any mode and confirms nothing.
type mode int

const (
	browseMode mode = iota
	detailMode
	filterMode
	paletteMode
	formMode
	reviewMode
	runningMode
	helpMode
)

var modeNames = map[mode]string{browseMode: "browse", detailMode: "detail", filterMode: "filter", paletteMode: "palette",
	formMode: "form", reviewMode: "review", runningMode: "running", helpMode: "help"}

const minWidth, minHeight = 80, 24

// Model is the cockpit's Bubble Tea model. It holds view state only; every
// fact comes from the Source and every action goes through the Runner.
type Model struct {
	cfg           Config
	width, height int
	// focus is the panel that receives the keys. area is the area of the
	// last focused panel among [1]–[5]: its detail and actions are the
	// ones the main panel shows (F018-FR-010, R-02).
	focus  panelID
	subTab int // of panel [3]: 0 Environment, 1 Agents
	// mainScroll and logScroll are the first lines shown by [0] and [6]
	// when they have no marked line.
	mainScroll, logScroll int
	// log is this session's commands; running is the one in flight, as
	// its review showed it (F018-FR-011).
	log        []LogEntry
	logDropped int
	running    Text
	area       areaID
	mode       mode
	// back is the mode Esc returns to from help, the palette, a form or
	// a review.
	back mode

	generation  int
	evaluatedAt time.Time
	// update is the newer release to name on the bottom line, empty until
	// Config.Update delivers one (F019-FR-017).
	update Text

	featureStatus loadStatus
	features      []FeatureRow
	featureErr    Text
	lineAreas     [areaCount]area
	advisor       AdvisorView

	cursor  [areaCount]int // selected row (Features) or scroll (others)
	filters [areaCount]string
	// selectedID keeps the selected feature across a reload (F012-FR-015).
	selectedID string

	filterInput   input
	actionCursor  int
	paletteInput  input
	paletteCursor int

	form   formState
	review reviewState

	status      Text
	pendingTerm bool
	// wrap makes fit wrap instead of cut, for the 012 bodies drawn in the
	// main panel, where nothing a person must read may be lost.
	wrap     bool
	exitCode int
}

type formState struct {
	action Action
	row    FeatureRow
	inputs []input
	field  int
	err    string
}

type reviewState struct {
	action         Action
	args           []string
	confirmFocused bool
	// fromForm: Esc and Back return to the form, not to the list.
	fromForm bool
}

// New returns a model whose Init evaluates every area.
func New(cfg Config) Model {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Context == nil {
		cfg.Context = context.Background()
	}
	return Model{cfg: cfg, focus: featuresPanel, area: featuresArea}
}

// setFocus focuses p and, for a panel that presents an area, selects that
// area (data-model "Panel").
func (m *Model) setFocus(p panelID) {
	if p != mainPanel {
		m.mainScroll = 0
	}
	m.focus = p
	switch p {
	case statusPanel:
		m.area = dashboardArea
	case featuresPanel:
		m.area = featuresArea
	case envAgentsPanel:
		m.area = environmentArea
		if m.subTab == 1 {
			m.area = agentsArea
		}
	case repositoryPanel:
		m.area = repositoryArea
	case advisorPanel:
		m.area = advisorArea
	}
}

// ExitCode is the process exit code once the program has quit:
// 0 for q and Ctrl-C, 130 for an interrupt signal, 143 for termination.
func (m Model) ExitCode() int { return m.exitCode }

// AreaName names the current area.
func (m Model) AreaName() string { return areaNames[m.area] }

// Mode names the current mode, for tests and diagnostics.
func (m Model) Mode() string { return modeNames[m.mode] }

// SelectedFeature is the raw identifier of the selected feature, or "".
func (m Model) SelectedFeature() string {
	if row := m.selectedRow(); row != nil {
		return row.ID
	}
	return ""
}

// Init evaluates every area concurrently (F012-FR-006).
func (m Model) Init() tea.Cmd {
	if m.cfg.Update != nil {
		return tea.Batch(m.loadCmds(1), waitUpdate(m.cfg.Update))
	}
	return m.loadCmds(1)
}

// updateMsg carries the newer release internal/app found.
type updateMsg struct{ version string }

// waitUpdate blocks on the channel once: a value becomes an updateMsg, a
// closed channel nothing.
func waitUpdate(ch <-chan string) tea.Cmd {
	return func() tea.Msg {
		if v, ok := <-ch; ok {
			return updateMsg{version: v}
		}
		return nil
	}
}

type featuresLoadedMsg struct {
	generation int
	rows       []FeatureRow
	err        error
}

type linesLoadedMsg struct {
	generation int
	area       areaID
	lines      []Text
	err        error
}

type advisorLoadedMsg struct {
	generation int
	view       AdvisorView
	err        error
}

// execDoneMsg is the callback of a command handed to the terminal.
type execDoneMsg struct{ err error }

func (m Model) loadCmds(generation int) tea.Cmd {
	ctx, source := m.cfg.Context, m.cfg.Source
	lineCmd := func(id areaID, load func(context.Context) ([]Text, error)) tea.Cmd {
		return func() tea.Msg {
			lines, err := load(ctx)
			return linesLoadedMsg{generation: generation, area: id, lines: lines, err: err}
		}
	}
	return tea.Batch(
		func() tea.Msg {
			rows, err := source.LoadFeatures(ctx)
			return featuresLoadedMsg{generation: generation, rows: rows, err: err}
		},
		lineCmd(environmentArea, source.LoadEnvironment),
		lineCmd(agentsArea, source.LoadAgents),
		lineCmd(repositoryArea, source.LoadRepository),
		func() tea.Msg {
			view, err := source.LoadAdvisor(ctx)
			return advisorLoadedMsg{generation: generation, view: view, err: err}
		},
	)
}

// reload starts a new evaluation. Every area drops its previous data, so
// nothing stale is shown as current.
func (m Model) reload() (Model, tea.Cmd) {
	if row := m.selectedRow(); row != nil {
		m.selectedID = row.ID
	}
	m.generation++
	m.evaluatedAt = m.cfg.Now()
	m.featureStatus, m.features, m.featureErr = loading, nil, Text{}
	for i := range m.lineAreas {
		m.lineAreas[i] = area{}
	}
	m.advisor = AdvisorView{}
	return m, m.loadCmds(m.generation + 1)
}

func (m Model) tooSmall() bool { return m.width < minWidth || m.height < minHeight }

// Update handles one message.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case featuresLoadedMsg:
		if msg.generation != m.generation+1 {
			return m, nil
		}
		if m.evaluatedAt.IsZero() {
			m.evaluatedAt = m.cfg.Now()
		}
		if msg.err != nil {
			m.featureStatus, m.features, m.featureErr = failed, nil, Sanitize(msg.err.Error())
		} else {
			m.featureStatus, m.features = ready, msg.rows
			m.restoreSelection()
		}
		return m, nil
	case linesLoadedMsg:
		if msg.generation != m.generation+1 {
			return m, nil
		}
		if msg.err != nil {
			m.lineAreas[msg.area] = area{status: failed, err: Sanitize(msg.err.Error())}
		} else {
			m.lineAreas[msg.area] = area{status: ready, lines: msg.lines}
		}
		return m, nil
	case advisorLoadedMsg:
		if msg.generation != m.generation+1 {
			return m, nil
		}
		if msg.err != nil {
			m.lineAreas[advisorArea] = area{status: failed, err: Sanitize(msg.err.Error())}
		} else {
			m.lineAreas[advisorArea], m.advisor = area{status: ready, lines: msg.view.Lines}, msg.view
		}
		return m, nil
	case updateMsg:
		m.update = Sanitize(msg.version)
		return m, nil
	case SignalMsg:
		return m.handleSignal(msg)
	case execDoneMsg:
		return m.commandReturned(msg.err)
	case tea.PasteMsg:
		return m.handlePaste(msg.Content), nil
	case tea.MouseMsg:
		return m.handleMouse(msg)
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

// handleSignal applies R-04: while a command runs, an interrupt is the
// command's and termination waits for it to return.
func (m Model) handleSignal(msg SignalMsg) (tea.Model, tea.Cmd) {
	if m.mode == runningMode {
		if msg.Terminate {
			m.pendingTerm = true
		}
		return m, nil
	}
	if msg.Terminate {
		return m.quit(143)
	}
	return m.quit(130)
}

func (m Model) quit(code int) (tea.Model, tea.Cmd) {
	m.exitCode = code
	return m, tea.Quit
}

func (m Model) commandReturned(err error) (tea.Model, tea.Cmd) {
	if m.mode != runningMode {
		return m, nil
	}
	status, outcome := classify(err)
	m.status = Sanitize(status)
	m.appendLog(outcome)
	m.mode = m.back
	if m.pendingTerm {
		return m.quit(143)
	}
	return m.reload()
}

func (m Model) handlePaste(content string) Model {
	switch m.mode {
	case formMode:
		m.form.inputs[m.form.field].insert(content)
	case filterMode:
		m.filterInput.insert(content)
		m.filters[m.area] = m.filterInput.value()
	case paletteMode:
		m.paletteInput.insert(content)
		m.paletteCursor = 0
	}
	return m
}

func (m Model) handleKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	name := k.String()
	if m.mode == runningMode {
		return m, nil // the terminal belongs to the command
	}
	if name == "ctrl+c" {
		return m.quit(0)
	}
	if m.width == 0 || m.tooSmall() {
		return m, nil
	}
	switch m.mode {
	case formMode:
		return m.formKey(k)
	case reviewMode:
		return m.reviewKey(name)
	case filterMode:
		return m.filterKey(k), nil
	case paletteMode:
		return m.paletteKey(k)
	case helpMode:
		if name == "esc" || name == "?" || name == "q" {
			m.mode = m.back
		}
		return m, nil
	case detailMode:
		return m.detailKey(name)
	}
	return m.browseKey(name)
}

// panelKey handles the keys of F018-FR-013 shared by browse and detail
// modes: a digit focuses its panel, and ] or [ change panel 3's sub-tab.
// Both return to browse mode.
func (m *Model) panelKey(name string) bool {
	switch {
	case len(name) == 1 && name[0] >= '0' && name[0] < '0'+byte(panelCount):
		m.setFocus(panelID(name[0] - '0'))
	case (name == "]" || name == "[") && m.focus == envAgentsPanel:
		m.subTab = 1 - m.subTab // two sub-tabs: next and previous agree
		m.setFocus(envAgentsPanel)
	case name == "]" || name == "[":
		return true
	default:
		return false
	}
	m.mode = browseMode
	return true
}

// scroll moves panel [0] or [6] by delta lines, within its content.
func (m *Model) scroll(delta int) {
	p := m.focus
	w, h := m.width-2, m.height-4
	if r, ok := layout(m.width, m.height, m.focus, m.mode).rects[p]; ok {
		w, h = r.w-2, r.h-2
	}
	last := max(0, len(m.panelContent(p, w, h).lines)-h)
	if p == mainPanel {
		m.mainScroll = max(0, min(min(m.mainScroll, last)+delta, last))
	} else {
		m.logScroll = max(0, min(min(m.logScroll, last)+delta, last))
	}
}

func (m Model) browseKey(name string) (tea.Model, tea.Cmd) {
	if m.panelKey(name) {
		return m, nil
	}
	switch name {
	case "q":
		return m.quit(0)
	case "tab":
		m.setFocus((m.focus + 1) % panelCount)
	case "shift+tab":
		m.setFocus((m.focus + panelCount - 1) % panelCount)
	case "j", "down":
		if m.focus == mainPanel || m.focus == logPanel {
			m.scroll(1)
		} else {
			m.move(1)
		}
	case "k", "up":
		if m.focus == mainPanel || m.focus == logPanel {
			m.scroll(-1)
		} else {
			m.move(-1)
		}
	case "enter":
		if len(m.areaActions()) > 0 && (m.area != featuresArea || m.selectedRow() != nil) {
			m.mode, m.actionCursor = detailMode, 0
		}
	case "/":
		if m.focus >= featuresPanel && m.focus <= advisorPanel {
			m.mode = filterMode
			m.filterInput = input{runes: []rune(m.filters[m.area]), cursor: len([]rune(m.filters[m.area]))}
		}
	case ":", "ctrl+p":
		m.openPalette()
	case "?":
		m.back, m.mode = m.mode, helpMode
	case "r":
		return m.reload()
	}
	return m, nil
}

func (m Model) detailKey(name string) (tea.Model, tea.Cmd) {
	if m.panelKey(name) {
		return m, nil
	}
	actions := m.areaActions()
	switch name {
	case "esc":
		m.mode = browseMode
	case "j", "down":
		m.actionCursor = min(m.actionCursor+1, len(actions)-1)
	case "k", "up":
		m.actionCursor = max(m.actionCursor-1, 0)
	case "enter":
		if m.actionCursor < len(actions) {
			return m.startAction(actions[m.actionCursor], detailMode), nil
		}
	case ":", "ctrl+p":
		m.openPalette()
	case "?":
		m.back, m.mode = m.mode, helpMode
	case "r":
		return m.reload()
	}
	return m, nil
}

func (m Model) filterKey(k tea.KeyPressMsg) Model {
	switch k.String() {
	case "esc":
		m.filters[m.area] = ""
		m.mode = browseMode
	case "enter":
		m.mode = browseMode
	default:
		if m.filterInput.handleKey(k) {
			m.filters[m.area] = m.filterInput.value()
			m.cursor[m.area] = 0
		}
	}
	return m
}

func (m *Model) openPalette() {
	m.back, m.mode = m.mode, paletteMode
	m.paletteInput, m.paletteCursor = input{}, 0
}

// paletteEntry is one palette line: a panel, the help or an action.
type paletteEntry struct {
	title     string
	panel     panelID
	subTab    int
	help      bool
	action    *Action
	available bool
	reason    string
}

// goToEntries keep one entry per area (F012-FR-014, analysis C1): the
// Environment and Agents entries focus [3] on their sub-tab.
var goToEntries = []paletteEntry{
	{title: "Go to Detail", panel: mainPanel},
	{title: "Go to Status", panel: statusPanel},
	{title: "Go to Features", panel: featuresPanel},
	{title: "Go to Environment", panel: envAgentsPanel},
	{title: "Go to Agents", panel: envAgentsPanel, subTab: 1},
	{title: "Go to Repository", panel: repositoryPanel},
	{title: "Go to Advisor", panel: advisorPanel},
	{title: "Go to Command log", panel: logPanel},
	{title: "Help", help: true},
}

func (m Model) paletteEntries() []paletteEntry {
	query := strings.ToLower(m.paletteInput.value())
	var entries []paletteEntry
	for _, entry := range goToEntries {
		entry.available = true
		entries = append(entries, entry)
	}
	row := m.selectedRow()
	for _, action := range Actions() {
		ok, reason := action.Available(row)
		entries = append(entries, paletteEntry{title: action.Title, action: &action, available: ok, reason: reason})
	}
	var matches []paletteEntry
	for _, entry := range entries {
		if strings.Contains(strings.ToLower(entry.title), query) {
			matches = append(matches, entry)
		}
	}
	return matches
}

func (m Model) paletteKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	entries := m.paletteEntries()
	switch k.String() {
	case "esc":
		m.mode = m.back
	case "down", "ctrl+n":
		m.paletteCursor = max(0, min(m.paletteCursor+1, len(entries)-1))
	case "up":
		m.paletteCursor = max(m.paletteCursor-1, 0)
	case "enter":
		if m.paletteCursor < 0 || m.paletteCursor >= len(entries) {
			return m, nil
		}
		entry := entries[m.paletteCursor]
		if entry.help {
			m.mode = helpMode
			return m, nil
		}
		if entry.action == nil {
			if entry.panel == envAgentsPanel {
				m.subTab = entry.subTab
			}
			m.setFocus(entry.panel)
			m.mode = browseMode
			return m, nil
		}
		if !entry.available {
			m.status = Sanitize(entry.title + " is unavailable: " + entry.reason)
			return m, nil
		}
		return m.startAction(*entry.action, browseMode), nil
	default:
		if m.paletteInput.handleKey(k) {
			m.paletteCursor = 0
		}
	}
	return m, nil
}

// startAction opens the form, or the review when the action needs no
// value. It re-checks availability, so no path starts an unavailable one.
func (m Model) startAction(action Action, back mode) Model {
	var row FeatureRow
	selected := m.selectedRow()
	if action.Feature {
		if ok, reason := action.Available(selected); !ok {
			m.status = Sanitize(action.Title + " is unavailable: " + reason)
			return m
		}
		row = *selected
	}
	m.back = back
	if len(action.Fields) == 0 {
		m.review = reviewState{action: action, args: action.Argv(row, nil)}
		m.mode = reviewMode
		return m
	}
	m.form = formState{action: action, row: row, inputs: make([]input, len(action.Fields))}
	m.mode = formMode
	return m
}

func (m Model) formKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	last := len(m.form.inputs) - 1
	switch k.String() {
	case "esc":
		m.mode = m.back
	case "tab", "down":
		m.form.field = min(m.form.field+1, last)
	case "shift+tab", "up":
		m.form.field = max(m.form.field-1, 0)
	case "enter":
		if m.form.field < last {
			m.form.field++
			return m, nil
		}
		values := make([]string, len(m.form.inputs))
		for i := range m.form.inputs {
			values[i] = m.form.inputs[i].value()
		}
		refusal := m.form.action.ValidateFor(m.form.row, values)
		if refusal == "" && m.form.action.ID == AdviseAsk && len(m.advisor.Agents) > 0 && !slices.Contains(m.advisor.Agents, values[0]) {
			refusal = "not a catalog agent"
		}
		if refusal != "" {
			m.form.err = refusal
			return m, nil
		}
		m.form.err = ""
		m.review = reviewState{action: m.form.action, args: m.form.action.Argv(m.form.row, values), fromForm: true}
		m.mode = reviewMode
	default:
		m.form.inputs[m.form.field].handleKey(k)
	}
	return m, nil
}

// reviewKey: only Tab focuses Confirm and only Enter on it runs the
// command, once (F012-FR-009, FR-012, R-06).
func (m Model) reviewKey(name string) (tea.Model, tea.Cmd) {
	switch name {
	case "tab":
		m.review.confirmFocused = true
	case "shift+tab":
		m.review.confirmFocused = false
	case "esc":
		m.leaveReview()
	case "enter":
		if !m.review.confirmFocused {
			m.leaveReview()
			return m, nil
		}
		args := m.review.args
		m.running = Sanitize(m.cfg.Runner.Preview(args))
		m.review = reviewState{}
		m.mode = runningMode
		m.status = Text{}
		return m, tea.Exec(m.cfg.Runner.Command(args), func(err error) tea.Msg { return execDoneMsg{err: err} })
	}
	return m, nil
}

func (m *Model) leaveReview() {
	if m.review.fromForm {
		m.mode = formMode
	} else {
		m.mode = m.back
	}
	m.review = reviewState{}
}

// areaActions are the actions the current area offers in its detail.
func (m Model) areaActions() []Action {
	var ids []ActionID
	switch m.area {
	case featuresArea:
		ids = []ActionID{RunAgent, Approve, Abandon, OpenSpec, OpenPlan, OpenTasks, OpenFile}
	case agentsArea:
		ids = []ActionID{Setup}
	case repositoryArea:
		ids = []ActionID{Init, CommitValidate}
	case advisorArea:
		ids = []ActionID{AdvisePlan, AdviseApply, AdviseAsk}
	}
	var out []Action
	for _, id := range ids {
		out = append(out, ActionByID(id))
	}
	return out
}

// visibleRows are the indexes of the features matching the filter.
func (m Model) visibleRows() []int {
	query := strings.ToLower(m.filters[featuresArea])
	var out []int
	for i, row := range m.features {
		if strings.Contains(strings.ToLower(row.Name.String()), query) {
			out = append(out, i)
		}
	}
	return out
}

func (m Model) selectedRow() *FeatureRow {
	visible := m.visibleRows()
	if len(visible) == 0 {
		return nil
	}
	i := min(m.cursor[featuresArea], len(visible)-1)
	return &m.features[visible[i]]
}

func (m *Model) restoreSelection() {
	visible := m.visibleRows()
	m.cursor[featuresArea] = min(m.cursor[featuresArea], max(len(visible)-1, 0))
	for i, index := range visible {
		if m.features[index].ID == m.selectedID {
			m.cursor[featuresArea] = i
		}
	}
}

// visibleLines are the lines of a line area matching its filter.
func (m Model) visibleLines(id areaID) []Text {
	query := strings.ToLower(m.filters[id])
	if query == "" {
		return m.lineAreas[id].lines
	}
	var out []Text
	for _, line := range m.lineAreas[id].lines {
		if strings.Contains(strings.ToLower(line.String()), query) {
			out = append(out, line)
		}
	}
	return out
}

func (m *Model) move(delta int) {
	var count int
	switch m.area {
	case featuresArea:
		count = len(m.visibleRows())
	case environmentArea, agentsArea, repositoryArea, advisorArea:
		count = len(m.visibleLines(m.area))
	default:
		return
	}
	m.cursor[m.area] = max(0, min(m.cursor[m.area]+delta, count-1))
	m.mainScroll = 0
	if row := m.selectedRow(); row != nil && m.area == featuresArea {
		m.selectedID = row.ID
	}
}
