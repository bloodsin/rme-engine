//go:build editor

/******************************************************************************/
/* diagnostics_overlay.go                                                     */
/******************************************************************************/
/*                            This file is part of                            */
/*                                KAIJU ENGINE                                */
/*                          https://kaijuengine.com/                          */
/******************************************************************************/
/* MIT License                                                                */
/*                                                                            */
/* Copyright (c) 2023-present Kaiju Engine authors (AUTHORS.md).              */
/* Copyright (c) 2015-present Brent Farris.                                   */
/*                                                                            */
/* May all those that this source may reach be blessed by the LORD and find   */
/* peace and joy in life.                                                     */
/* Everyone who drinks of this water will be thirsty again; but whoever       */
/* drinks of the water that I will give him shall never thirst; John 4:13-14  */
/*                                                                            */
/* Permission is hereby granted, free of charge, to any person obtaining a    */
/* copy of this software and associated documentation files (the "Software"), */
/* to deal in the Software without restriction, including without limitation  */
/* the rights to use, copy, modify, merge, publish, distribute, sublicense,   */
/* and/or sell copies of the Software, and to permit persons to whom the      */
/* Software is furnished to do so, subject to the following conditions:       */
/*                                                                            */
/* The above copyright notice and this permission notice shall be included in */
/* all copies or substantial portions of the Software.                        */
/*                                                                            */
/* THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS    */
/* OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF                 */
/* MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.     */
/* IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY       */
/* CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT  */
/* OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE      */
/* OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.                              */
/******************************************************************************/

package diagnostics

import (
	"kaiju/engine"
	"kaiju/engine/ui"
	"kaiju/engine/ui/markup"
	"kaiju/engine/ui/markup/document"
	"kaiju/platform/profiler/tracing"
)

type DiagnosticsOverlay struct {
	doc   *document.Document
	uiMan ui.Manager
	data  DiagnosticsData
}

type DiagnosticsData struct {
	Title            string
	EngineName       string
	BuildType        string
	SteamDetected    string
	NetSessionActive string
}

// Show creates and displays the RavenMark diagnostics overlay
func Show(host *engine.Host, onClose func()) (*DiagnosticsOverlay, error) {
	defer tracing.NewRegion("diagnostics.Show").End()
	d := &DiagnosticsOverlay{}
	d.uiMan.Init(host)
	d.refreshData()

	var err error
	d.doc, err = markup.DocumentFromHTMLAsset(&d.uiMan, "editor/ui/overlay/rme_diagnostics.go.html",
		d.data, map[string]func(*document.Element){
			"refresh": d.refresh,
			"close":   func(e *document.Element) { d.Close(onClose) },
		})
	if err != nil {
		return d, err
	}
	return d, nil
}

// Close destroys the diagnostics overlay
func (d *DiagnosticsOverlay) Close(onClose func()) {
	defer tracing.NewRegion("DiagnosticsOverlay.Close").End()
	d.doc.Destroy()
	if onClose != nil {
		onClose()
	}
}

// refresh re-evaluates diagnostics and updates the UI
func (d *DiagnosticsOverlay) refresh(e *document.Element) {
	defer tracing.NewRegion("DiagnosticsOverlay.refresh").End()
	d.refreshData()
	d.updateUI()
}

// refreshData evaluates all diagnostic checks
func (d *DiagnosticsOverlay) refreshData() {
	d.data = DiagnosticsData{
		Title:            "RavenMark Diagnostics",
		EngineName:       "RavenMark Engine",
		BuildType:        "Editor",
		SteamDetected:    boolToString(checkSteamAvailable()),
		NetSessionActive: boolToString(checkNetSessionActive()),
	}
}

// updateUI refreshes the displayed values in the UI
func (d *DiagnosticsOverlay) updateUI() {
	if engineName, ok := d.doc.GetElementById("engineName"); ok {
		engineName.InnerLabel().SetText(d.data.EngineName)
	}
	if buildType, ok := d.doc.GetElementById("buildType"); ok {
		buildType.InnerLabel().SetText(d.data.BuildType)
	}
	if steamDetected, ok := d.doc.GetElementById("steamDetected"); ok {
		steamDetected.InnerLabel().SetText(d.data.SteamDetected)
	}
	if netSession, ok := d.doc.GetElementById("netSessionActive"); ok {
		netSession.InnerLabel().SetText(d.data.NetSessionActive)
	}
}

// checkSteamAvailable detects if Steam API is available (stubbed)
func checkSteamAvailable() bool {
	// TODO: Implement actual Steam API detection
	// For now, return false as placeholder
	return false
}

// checkNetSessionActive checks if network session is active (stubbed)
func checkNetSessionActive() bool {
	// TODO: Implement actual network session check
	// For now, return false as placeholder
	return false
}

// boolToString converts boolean to "true"/"false" string
func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
