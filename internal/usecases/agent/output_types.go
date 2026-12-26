package agent

import (
	"dotnote/internal/usecases/agent/bridge"
	"dotnote/internal/usecases/foldersync"
)

type (
	NoteSnapshotOutputData struct {
		ID         string  `json:"id"`
		Title      string  `json:"title"`
		Body       string  `json:"body"`
		NotebookID *string `json:"notebookId"`
		UpdatedAt  float64 `json:"updatedAt"`
		Status     string  `json:"status"`
	}

	FolderLinkOutputData struct {
		Folder     string                              `json:"folder"`
		Files      int                                 `json:"files"`
		Subfolders []string                            `json:"subfolders"`
		Exports    int                                 `json:"exports"`
		Name       string                              `json:"name"`
		Relink     *foldersync.RelinkPreviewOutputData `json:"relink,omitempty"`
	}

	ProposalOutputData struct {
		ID         string                  `json:"id"`
		NotebookID string                  `json:"notebookId"`
		NoteID     string                  `json:"noteId,omitempty"`
		Title      string                  `json:"title"`
		Kind       string                  `json:"kind"`
		Before     string                  `json:"before"`
		After      string                  `json:"after"`
		TemplateID string                  `json:"templateId,omitempty"`
		Expected   *NoteSnapshotOutputData `json:"expected,omitempty"`
		Name       string                  `json:"name"`
		SessionID  string                  `json:"sessionId"`
		CreatedAt  int64                   `json:"createdAt"`
		Busy       bool                    `json:"busy"`
		Link       *FolderLinkOutputData   `json:"link,omitempty"`
	}

	ProposalSummaryOutputData struct {
		ID         string `json:"id"`
		NotebookID string `json:"notebookId"`
		NoteID     string `json:"noteId,omitempty"`
		Title      string `json:"title"`
		Kind       string `json:"kind"`
		Name       string `json:"name"`
		SessionID  string `json:"sessionId"`
		CreatedAt  int64  `json:"createdAt"`
		Busy       bool   `json:"busy"`
	}

	ClientOutputData struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Project     string `json:"project"`
		ConnectedAt int64  `json:"connectedAt"`
	}

	ActivityOutputData struct {
		Name      string  `json:"name"`
		Type      string  `json:"type"`
		NoteID    *string `json:"noteId"`
		SessionID string  `json:"sessionId"`
		At        int64   `json:"at"`
	}

	StateOutputData struct {
		Enabled         bool                        `json:"enabled"`
		SocketPath      string                      `json:"socketPath"`
		Books           []string                    `json:"books"`
		Writes          bool                        `json:"writes"`
		DirectWrite     bool                        `json:"directWrite"`
		RestoreOnLaunch bool                        `json:"restoreOnLaunch"`
		Clients         []ClientOutputData          `json:"clients"`
		Pending         []ProposalSummaryOutputData `json:"pending"`
		Activity        []ActivityOutputData        `json:"activity"`
		ConnectionSound bool                        `json:"connectionSound"`
		ProposalSound   bool                        `json:"proposalSound"`
	}
)

func toFolderLinkOutputData(link *bridge.FolderLink) *FolderLinkOutputData {
	if link == nil {
		return nil
	}
	data := &FolderLinkOutputData{Folder: link.Folder, Files: link.Files, Subfolders: link.Subfolders, Exports: link.Exports, Name: link.Name}
	if link.Relink != nil {
		preview := foldersync.RelinkPreviewOutputData(*link.Relink)
		data.Relink = &preview
	}
	return data
}

func toProposalOutputData(proposal bridge.Proposal) ProposalOutputData {
	var expected *NoteSnapshotOutputData
	if proposal.Expected != nil {
		snapshot := NoteSnapshotOutputData(*proposal.Expected)
		expected = &snapshot
	}
	return ProposalOutputData{
		ID:         proposal.ID,
		NotebookID: proposal.NotebookID,
		NoteID:     proposal.NoteID,
		Title:      proposal.Title,
		Kind:       proposal.Kind,
		Before:     proposal.Before,
		After:      proposal.After,
		TemplateID: proposal.TemplateID,
		Expected:   expected,
		Name:       proposal.Name,
		SessionID:  proposal.SessionID,
		CreatedAt:  proposal.CreatedAt,
		Busy:       proposal.Busy,
		Link:       toFolderLinkOutputData(proposal.Link),
	}
}

func toProposalSummaryOutputData(proposal bridge.Proposal) ProposalSummaryOutputData {
	return ProposalSummaryOutputData{
		ID:         proposal.ID,
		NotebookID: proposal.NotebookID,
		NoteID:     proposal.NoteID,
		Title:      proposal.Title,
		Kind:       proposal.Kind,
		Name:       proposal.Name,
		SessionID:  proposal.SessionID,
		CreatedAt:  proposal.CreatedAt,
		Busy:       proposal.Busy,
	}
}

func ToStateOutputData(state bridge.State) StateOutputData {
	data := StateOutputData{
		Enabled:         state.Enabled,
		SocketPath:      state.SocketPath,
		Books:           state.Books,
		Writes:          state.Writes,
		DirectWrite:     state.DirectWrite,
		RestoreOnLaunch: state.RestoreOnLaunch,
		Clients:         make([]ClientOutputData, 0, len(state.Clients)),
		Pending:         make([]ProposalSummaryOutputData, 0, len(state.Pending)),
		ConnectionSound: state.ConnectionSound,
		ProposalSound:   state.ProposalSound,
	}
	for _, client := range state.Clients {
		data.Clients = append(data.Clients, ClientOutputData(client))
	}
	for _, proposal := range state.Pending {
		data.Pending = append(data.Pending, toProposalSummaryOutputData(proposal))
	}
	for _, activity := range state.Activity {
		data.Activity = append(data.Activity, ActivityOutputData(activity))
	}
	return data
}
