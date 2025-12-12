//go:build editor

/******************************************************************************/
/* netsession_inspector.go                                                    */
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

package netsession

import (
	"fmt"
	"kaiju/engine"
	"kaiju/engine/ui"
	"kaiju/engine/ui/markup"
	"kaiju/engine/ui/markup/document"
	"kaiju/platform/profiler/tracing"
)

type NetSessionInspector struct {
	doc         *document.Document
	uiMan       ui.Manager
	data        NetSessionData
	playerList  *document.Element
	playerEntry *document.Element
	stubSession *StubNetSession
}

type NetSessionData struct {
	Title         string
	SessionActive string
	IsHost        string
	LocalPlayerID string
	PlayerCount   string
	Players       []PlayerData
}

type PlayerData struct {
	PlayerID string
	IsLocal  string
	IsHost   string
	SteamID  string
}

// Show creates and displays the RME NetSession Inspector
func Show(host *engine.Host, onClose func()) (*NetSessionInspector, error) {
	defer tracing.NewRegion("netsession.Show").End()
	n := &NetSessionInspector{}
	n.uiMan.Init(host)
	n.stubSession = &StubNetSession{}
	n.refreshData()

	var err error
	n.doc, err = markup.DocumentFromHTMLAsset(&n.uiMan, "editor/ui/overlay/rme_netsession.go.html",
		n.data, map[string]func(*document.Element){
			"refresh":  n.refresh,
			"simulate": n.simulate,
			"close":    func(e *document.Element) { n.Close(onClose) },
		})
	if err != nil {
		return n, err
	}

	n.playerList, _ = n.doc.GetElementById("playerList")
	n.playerEntry, _ = n.doc.GetElementById("playerEntry")
	n.playerEntry.UI.Hide()

	return n, nil
}

// Close destroys the NetSession inspector
func (n *NetSessionInspector) Close(onClose func()) {
	defer tracing.NewRegion("NetSessionInspector.Close").End()
	n.doc.Destroy()
	if onClose != nil {
		onClose()
	}
}

// refresh re-evaluates NetSession state and updates the UI
func (n *NetSessionInspector) refresh(e *document.Element) {
	defer tracing.NewRegion("NetSessionInspector.refresh").End()
	n.refreshData()
	n.updateUI()
}

// simulate creates a fake NetSession with test data
func (n *NetSessionInspector) simulate(e *document.Element) {
	defer tracing.NewRegion("NetSessionInspector.simulate").End()
	n.stubSession.SimulateSession()
	n.refreshData()
	n.updateUI()
}

// refreshData evaluates current NetSession state
func (n *NetSessionInspector) refreshData() {
	session := n.stubSession

	players := make([]PlayerData, 0, len(session.Players))
	for _, p := range session.Players {
		players = append(players, PlayerData{
			PlayerID: fmt.Sprintf("%d", p.ID),
			IsLocal:  boolToString(p.IsLocal),
			IsHost:   boolToString(p.IsHost),
			SteamID:  p.SteamID,
		})
	}

	n.data = NetSessionData{
		Title:         "RME NetSession Inspector",
		SessionActive: boolToString(session.Active),
		IsHost:        boolToString(session.IsHost),
		LocalPlayerID: fmt.Sprintf("%d", session.LocalPlayerID),
		PlayerCount:   fmt.Sprintf("%d", len(session.Players)),
		Players:       players,
	}
}

// updateUI refreshes all displayed values
func (n *NetSessionInspector) updateUI() {
	// Update session info
	if sessionActive, ok := n.doc.GetElementById("sessionActive"); ok {
		sessionActive.InnerLabel().SetText(n.data.SessionActive)
	}
	if isHost, ok := n.doc.GetElementById("isHost"); ok {
		isHost.InnerLabel().SetText(n.data.IsHost)
	}
	if localPlayerID, ok := n.doc.GetElementById("localPlayerID"); ok {
		localPlayerID.InnerLabel().SetText(n.data.LocalPlayerID)
	}
	if playerCount, ok := n.doc.GetElementById("playerCount"); ok {
		playerCount.InnerLabel().SetText(n.data.PlayerCount)
	}

	// Clear and rebuild player list
	n.clearPlayerList()
	n.populatePlayerList()
}

// clearPlayerList removes all player entries except the template
func (n *NetSessionInspector) clearPlayerList() {
	for i := len(n.playerList.Children) - 1; i >= 1; i-- {
		n.doc.RemoveElementWithoutApplyStyles(n.playerList.Children[i])
	}
	n.doc.ApplyStyles()
}

// populatePlayerList creates entries for all players
func (n *NetSessionInspector) populatePlayerList() {
	if len(n.data.Players) == 0 {
		return
	}

	entries := n.doc.DuplicateElementRepeatWithoutApplyStyles(n.playerEntry, len(n.data.Players))
	for i, player := range n.data.Players {
		entry := entries[i]

		if playerID := entry.FindElementById("playerID"); playerID != nil {
			playerID.InnerLabel().SetText(player.PlayerID)
		}
		if isLocal := entry.FindElementById("playerIsLocal"); isLocal != nil {
			isLocal.InnerLabel().SetText(player.IsLocal)
		}
		if isHost := entry.FindElementById("playerIsHost"); isHost != nil {
			isHost.InnerLabel().SetText(player.IsHost)
		}
		if steamID := entry.FindElementById("playerSteamID"); steamID != nil {
			steamID.InnerLabel().SetText(player.SteamID)
		}

		entry.UI.Show()
	}
	n.doc.ApplyStyles()
}

// boolToString converts boolean to "true"/"false" string
func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
