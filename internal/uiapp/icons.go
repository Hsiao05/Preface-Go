package uiapp

import "github.com/egoist/mygo/ui"

func svgIcon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	iconSparkle  = svgIcon(`<path d="M8 2l1.3 3.7L13 7l-3.7 1.3L8 12l-1.3-3.7L3 7l3.7-1.3L8 2z"/><path d="M12.5 11.5l.6 1.4 1.4.6-1.4.6-.6 1.4-.6-1.4-1.4-.6 1.4-.6.6-1.4z"/>`)
	iconCopy     = svgIcon(`<rect x="5" y="5" width="8.5" height="8.5" rx="1.5"/><path d="M11 5V3.5A1.5 1.5 0 0 0 9.5 2h-6A1.5 1.5 0 0 0 2 3.5v6A1.5 1.5 0 0 0 3.5 11H5"/>`)
	iconMic      = svgIcon(`<rect x="6" y="2" width="4" height="7" rx="2"/><path d="M3.5 7.5a4.5 4.5 0 0 0 9 0"/><path d="M8 12v2.5M6 14.5h4"/>`)
	iconStop     = svgIcon(`<rect x="4" y="4" width="8" height="8" rx="1.5" fill="currentColor"/>`)
	iconSettings = svgIcon(`<circle cx="8" cy="8" r="2.3"/><path d="M8 1.8v1.6M8 12.6v1.6M1.8 8h1.6M12.6 8h1.6M3.6 3.6l1.1 1.1M11.3 11.3l1.1 1.1M12.4 3.6l-1.1 1.1M4.7 11.3l-1.1 1.1"/>`)
	iconBook     = svgIcon(`<path d="M3 2.5h8.5A1.5 1.5 0 0 1 13 4v9.5H4.5A1.5 1.5 0 0 1 3 12V2.5z"/><path d="M5.5 2.5v11"/>`)
	iconPin      = svgIcon(`<path d="M9.5 2.5l4 4-2.5 2.5-1.5-.5-3 3-1-1 3-3-.5-1.5 1.5-3.5z"/><path d="M6.5 11.5L3 15"/>`)
	iconTrash    = svgIcon(`<path d="M3 4.5h10M6 4.5V3h4v1.5M4.5 4.5l.6 8.5a1 1 0 0 0 1 .9h3.8a1 1 0 0 0 1-.9l.6-8.5"/>`)
	iconUndo     = svgIcon(`<path d="M4 6h6a3.5 3.5 0 1 1 0 7H6.5"/><path d="M6 3.5L3.5 6 6 8.5"/>`)
	iconFile     = svgIcon(`<path d="M4 2h5l3 3v9H4V2z"/><path d="M9 2v3h3"/>`)
	iconCorpus   = svgIcon(`<rect x="2.5" y="2.5" width="11" height="11" rx="1.8"/><path d="M5 6h6M5 8.5h6M5 11h4"/>`)
	iconClose    = svgIcon(`<path d="M4.5 4.5l7 7M11.5 4.5l-7 7"/>`)
	iconGlobe    = svgIcon(`<circle cx="8" cy="8" r="5.5"/><path d="M2.8 8h10.4M8 2.5c1.8 2 1.8 9 0 11M8 2.5c-1.8 2-1.8 9 0 11"/>`)
	iconWand     = svgIcon(`<path d="M3 13L11.5 4.5M9.5 2.5l.6 1.4 1.4.6-1.4.6-.6 1.4-.6-1.4-1.4-.6 1.4-.6.6-1.4z"/>`)
	iconPlus     = svgIcon(`<path d="M8 3.5v9M3.5 8h9"/>`)
)
