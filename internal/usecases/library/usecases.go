package library

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	IndexStatus                IndexStatusUsecase
	LoadLibrary                LoadLibraryUsecase
	ListTemplates              ListTemplatesUsecase
	ListNotebookTemplates      ListNotebookTemplatesUsecase
	SearchNotes                SearchNotesUsecase
	GetNote                    GetNoteUsecase
	CreateNote                 CreateNoteUsecase
	CreateNoteFromTemplate     CreateNoteFromTemplateUsecase
	UpdateNote                 UpdateNoteUsecase
	UpdateNoteBody             UpdateNoteBodyUsecase
	SaveNoteEdit               SaveNoteEditUsecase
	SetNoteStatus              SetNoteStatusUsecase
	SetNoteTags                SetNoteTagsUsecase
	SetNotePinned              SetNotePinnedUsecase
	TrashNote                  TrashNoteUsecase
	RestoreNote                RestoreNoteUsecase
	RestoreRevision            RestoreRevisionUsecase
	MarkNoteAgentUnread        MarkNoteAgentUnreadUsecase
	MoveNote                   MoveNoteUsecase
	SetNotePublished           SetNotePublishedUsecase
	PatchNote                  PatchNoteUsecase
	DuplicateNote              DuplicateNoteUsecase
	DeleteNote                 DeleteNoteUsecase
	BulkUpdate                 BulkUpdateUsecase
	BulkRestore                BulkRestoreUsecase
	ReorderNotes               ReorderNotesUsecase
	AddNotebook                AddNotebookUsecase
	RenameNotebook             RenameNotebookUsecase
	MoveNotebook               MoveNotebookUsecase
	SetNotebookIcon            SetNotebookIconUsecase
	DeleteNotebook             DeleteNotebookUsecase
	ReorderNotebook            ReorderNotebookUsecase
	CreateNotebookFromTemplate CreateNotebookFromTemplateUsecase
	SaveTemplate               SaveTemplateUsecase
	DeleteTemplate             DeleteTemplateUsecase
	CreateExternalNote         CreateExternalNoteUsecase
	ListNotebooks              ListNotebooksUsecase
	ListTags                   ListTagsUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		IndexStatus:                NewIndexStatusUsecase(contextFactory),
		LoadLibrary:                NewLoadLibraryUsecase(contextFactory),
		ListTemplates:              NewListTemplatesUsecase(contextFactory),
		ListNotebookTemplates:      NewListNotebookTemplatesUsecase(contextFactory),
		SearchNotes:                NewSearchNotesUsecase(contextFactory),
		GetNote:                    NewGetNoteUsecase(contextFactory),
		CreateNote:                 NewCreateNoteUsecase(contextFactory),
		CreateNoteFromTemplate:     NewCreateNoteFromTemplateUsecase(contextFactory),
		UpdateNote:                 NewUpdateNoteUsecase(contextFactory),
		UpdateNoteBody:             NewUpdateNoteBodyUsecase(contextFactory),
		SaveNoteEdit:               NewSaveNoteEditUsecase(contextFactory),
		SetNoteStatus:              NewSetNoteStatusUsecase(contextFactory),
		SetNoteTags:                NewSetNoteTagsUsecase(contextFactory),
		SetNotePinned:              NewSetNotePinnedUsecase(contextFactory),
		TrashNote:                  NewTrashNoteUsecase(contextFactory),
		RestoreNote:                NewRestoreNoteUsecase(contextFactory),
		RestoreRevision:            NewRestoreRevisionUsecase(contextFactory),
		MarkNoteAgentUnread:        NewMarkNoteAgentUnreadUsecase(contextFactory),
		MoveNote:                   NewMoveNoteUsecase(contextFactory),
		SetNotePublished:           NewSetNotePublishedUsecase(contextFactory),
		PatchNote:                  NewPatchNoteUsecase(contextFactory),
		DuplicateNote:              NewDuplicateNoteUsecase(contextFactory),
		DeleteNote:                 NewDeleteNoteUsecase(contextFactory),
		BulkUpdate:                 NewBulkUpdateUsecase(contextFactory),
		BulkRestore:                NewBulkRestoreUsecase(contextFactory),
		ReorderNotes:               NewReorderNotesUsecase(contextFactory),
		AddNotebook:                NewAddNotebookUsecase(contextFactory),
		RenameNotebook:             NewRenameNotebookUsecase(contextFactory),
		MoveNotebook:               NewMoveNotebookUsecase(contextFactory),
		SetNotebookIcon:            NewSetNotebookIconUsecase(contextFactory),
		DeleteNotebook:             NewDeleteNotebookUsecase(contextFactory),
		ReorderNotebook:            NewReorderNotebookUsecase(contextFactory),
		CreateNotebookFromTemplate: NewCreateNotebookFromTemplateUsecase(contextFactory),
		SaveTemplate:               NewSaveTemplateUsecase(contextFactory),
		DeleteTemplate:             NewDeleteTemplateUsecase(contextFactory),
		CreateExternalNote:         NewCreateExternalNoteUsecase(contextFactory),
		ListNotebooks:              NewListNotebooksUsecase(contextFactory),
		ListTags:                   NewListTagsUsecase(contextFactory),
	}
}
