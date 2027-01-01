//go:build !android && !ios

package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type (
	DialogFilter struct {
		Name    string `json:"name"`
		Pattern string `json:"pattern"`
	}

	DialogAPI struct {
		access *profileAccess
	}

	ChooseFileRequest struct {
		Filters []DialogFilter `json:"filters"`
	}

	ChooseSaveFileRequest struct {
		DefaultName string         `json:"defaultName"`
		Filters     []DialogFilter `json:"filters"`
	}

	DialogOutput struct {
		Data string `json:"data"`
	}
)

func NewDialogAPI() *DialogAPI { return newDialogAPI(&profileAccess{}) }

func newDialogAPI(access *profileAccess) *DialogAPI { return &DialogAPI{access: access} }

func filters(requests []DialogFilter) []runtime.FileFilter {
	out := make([]runtime.FileFilter, 0, len(requests))
	for _, filter := range requests {
		if filter.Name != "" && filter.Pattern != "" {
			out = append(out, runtime.FileFilter{DisplayName: filter.Name, Pattern: filter.Pattern})
		}
	}
	return out
}

func (a *DialogAPI) choose(open func(context.Context) (string, error)) (*DialogOutput, error) {
	return respond(a.access, func(context.Context) (*DialogOutput, apperrors.ApplicationError) {
		if a.access.ctx == nil {
			return nil, apperrors.NewApplicationError(mappings.DesktopNotReadyError, nil)
		}
		path, err := open(a.access.ctx)
		if err != nil {
			return nil, apperrors.Wrap(mappings.UnexpectedError, err)
		}
		return &DialogOutput{Data: path}, nil
	})
}

func (a *DialogAPI) ChooseFile(request ChooseFileRequest) (*DialogOutput, error) {
	return a.choose(func(ctx context.Context) (string, error) {
		return runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{Title: "Choose file", Filters: filters(request.Filters)})
	})
}

func (a *DialogAPI) ChooseDirectory() (*DialogOutput, error) {
	return a.choose(func(ctx context.Context) (string, error) {
		return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{Title: "Choose folder"})
	})
}

func (a *DialogAPI) ChooseSaveFile(request ChooseSaveFileRequest) (*DialogOutput, error) {
	return a.choose(func(ctx context.Context) (string, error) {
		return runtime.SaveFileDialog(ctx, runtime.SaveDialogOptions{Title: "Save file", DefaultFilename: request.DefaultName, Filters: filters(request.Filters)})
	})
}
