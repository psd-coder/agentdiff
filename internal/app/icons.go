package app

import "github.com/egoist/mygo/ui"

// The sizes of the icons, in DIPs. An icon is as high as its font size.
const (
	// iconSmall is a chevron, or a mark next to small text.
	iconSmall = 12
	// iconRow is the icon of a small button in a row of a list.
	iconRow = 13
	// iconMenu is the icon of a picker row, and the magnifier of its
	// search field.
	iconMenu = 15
	// iconTool is the icon of a title bar button or a sidebar item.
	iconTool = 16
	// iconMore is the ⋯ button of a page header.
	iconMore = 18
	// iconTab is the icon of a Settings tab.
	iconTab = 22
)

// icon parses the shapes of a 24x24 stroked icon, drawn in the text color.
func icon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	chevronIcon  = icon(`<path d="m6 9 6 6 6-6"/>`)
	folderIcon   = icon(`<path d="M4 20h16a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.7-.9l-.8-1.2A2 2 0 0 0 7.9 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2z"/>`)
	branchIcon   = icon(`<path d="M6 3v12"/><circle cx="18" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><path d="M18 9a9 9 0 0 1-9 9"/>`)
	compareIcon  = icon(`<path d="M4 7h10M18 7h2M4 17h2M10 17h10"/><circle cx="16" cy="7" r="2"/><circle cx="8" cy="17" r="2"/>`)
	searchIcon   = icon(`<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/>`)
	plusIcon     = icon(`<path d="M12 5v14M5 12h14"/>`)
	trashIcon    = icon(`<path d="M3 6h18M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/>`)
	checkIcon    = icon(`<path d="M20 6 9 17l-5-5"/>`)
	editIcon     = icon(`<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/>`)
	commitIcon   = icon(`<circle cx="12" cy="12" r="3"/><path d="M3 12h6M15 12h6"/>`)
	layersIcon   = icon(`<path d="M12 3 3 8l9 5 9-5z"/><path d="m3 13 9 5 9-5"/>`)
	codeIcon     = icon(`<path d="m16 18 6-6-6-6M8 6l-6 6 6 6"/>`)
	messageIcon  = icon(`<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>`)
	overviewIcon = icon(`<path d="M2 4h6a4 4 0 0 1 4 4v13a3 3 0 0 0-3-3H2z"/><path d="M22 4h-6a4 4 0 0 0-4 4v13a3 3 0 0 1 3-3h7z"/>`)
	sendIcon     = icon(`<path d="m22 2-7 20-4-9-9-4z"/><path d="M22 2 11 13"/>`)
	filesIcon    = icon(`<path d="M15 2H8a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V7z"/><path d="M15 2v5h5"/><path d="M2 8v12a2 2 0 0 0 2 2h10"/>`)
	worktreeIcon = icon(`<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M9 3v18"/>`)
	paletteIcon  = icon(`<circle cx="13.5" cy="6.5" r=".5"/><circle cx="17.5" cy="10.5" r=".5"/><circle cx="8.5" cy="7.5" r=".5"/><circle cx="6.5" cy="12.5" r=".5"/><path d="M12 2a10 10 0 0 0 0 20c.9 0 1.6-.7 1.6-1.7 0-.4-.2-.8-.4-1.1-.3-.3-.4-.7-.4-1.1a1.6 1.6 0 0 1 1.6-1.7h2a5.6 5.6 0 0 0 5.6-5.5C22 6 17.5 2 12 2z"/>`)
	botIcon      = icon(`<path d="M12 8V4H8"/><rect x="4" y="8" width="16" height="12" rx="2"/><path d="M2 14h2M20 14h2M15 13v2M9 13v2"/>`)
	textIcon     = icon(`<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M10 9H8M16 13H8M16 17H8"/>`)
	moreIcon     = icon(`<circle cx="12" cy="12" r="10"/><path d="M7.5 12h.01M12 12h.01M16.5 12h.01" stroke-width="2.5"/>`)
	backIcon     = icon(`<path d="m15 18-6-6 6-6"/>`)
	forwardIcon  = icon(`<path d="m9 18 6-6-6-6"/>`)
	logIcon      = icon(`<path d="M15 12h-5M15 8h-5"/><path d="M19 17V5a2 2 0 0 0-2-2H4"/><path d="M8 21h12a2 2 0 0 0 2-2v-1a1 1 0 0 0-1-1H11a1 1 0 0 0-1 1v1a2 2 0 1 1-4 0V5a2 2 0 1 0-4 0v2a1 1 0 0 0 1 1h3"/>`)
	keyboardIcon = icon(`<rect x="2" y="4" width="20" height="16" rx="2"/><path d="M6 8h.01M10 8h.01M14 8h.01M18 8h.01M8 12h.01M12 12h.01M16 12h.01M7 16h10"/>`)
	// whitespaceIcon is a pilcrow, the sign editors use for the invisible
	// characters.
	whitespaceIcon = icon(`<path d="M13 4v16M17 4v16M19 4H9.5a4.5 4.5 0 0 0 0 9H13"/>`)
)
