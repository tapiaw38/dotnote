package webpage_test

import (
	"context"
	"errors"
	"testing"

	integration "dotnote/internal/adapters/integrations/webpage"
	"dotnote/internal/adapters/integrations/webpage/mocks"

	"dotnote/internal/adapters/integrations"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/webpage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func factory(client integration.Client) appcontext.Factory {
	return appcontext.NewFactory(nil, &integrations.Integrations{Web: client}, appcontext.Config{})
}

func TestGetPageTitle(t *testing.T) {
	const address = "https://example.com/a?token=secret"
	tests := map[string]struct {
		title string
		err   error
		want  string
		code  string
	}{
		"when the page has a title":    {title: " Guía\n[v2]\x00 ", want: "Guía [v2]"},
		"when it has no title":         {title: "  ", code: "webpage:title:not-found"},
		"when the address is local":    {err: integration.ErrBlockedAddress, code: "webpage:address:forbidden"},
		"when it is not allowed":       {err: integration.ErrInvalidAddress, code: "webpage:url:invalid"},
		"when it cannot be reached":    {err: integration.ErrUnreachable, code: "webpage:network:internal"},
		"when the page does not exist": {err: integration.ErrNotFound, code: "webpage:page:not-found"},
		"when the error is not known":  {err: errors.New("Get " + address), code: "webpage:network:internal"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			client := mocks.NewMockClient(gomock.NewController(t))
			client.EXPECT().Title(gomock.Any(), address).Return(tc.title, tc.err)
			output, err := webpage.NewGetPageTitleUsecase(factory(client)).Execute(context.Background(), webpage.GetPageTitleInput{URL: address})
			if tc.code == "" {
				require.Nil(t, err)
				assert.Equal(t, tc.want, output.Data.Title)
				return
			}
			assert.Equal(t, tc.code, err.Code())
			if err.Cause() != nil {
				assert.NotContains(t, err.Cause().Error(), "secret")
			}
		})
	}
}

func TestGetGitHubSnippet(t *testing.T) {
	const link = "https://github.com/o/r/blob/feat/x/src/a.ts#L2-L3"
	const raw = "https://raw.githubusercontent.com/o/r/feat/x/src/a.ts"
	tests := map[string]struct {
		address string
		file    string
		err     error
		fetched bool
		code    string
	}{
		"when the lines exist":       {address: link, file: "one\ntwo\nthree\nfour\n", fetched: true},
		"when the file is missing":   {address: link, err: integration.ErrNotFound, fetched: true, code: "webpage:file:not-found"},
		"when the file is too large": {address: link, err: integration.ErrTooLarge, fetched: true, code: "webpage:file-size:invalid"},
		"when the file is binary":    {address: link, file: "\x00\n\n\n", fetched: true, code: "webpage:file-type:invalid"},
		"when the file is short":     {address: link, file: "one\n", fetched: true, code: "webpage:line-range:invalid"},
		"when the range is too long": {address: "https://github.com/o/r/blob/main/a#L1-L501", code: "webpage:line-range:invalid"},
		"when the link is another":   {address: "https://example.com/a#L1", code: "webpage:file-link:invalid"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			client := mocks.NewMockClient(gomock.NewController(t))
			if tc.fetched {
				client.EXPECT().File(gomock.Any(), raw).Return([]byte(tc.file), tc.err)
			}
			output, err := webpage.NewGetGitHubSnippetUsecase(factory(client)).Execute(context.Background(), webpage.GetGitHubSnippetInput{URL: tc.address})
			if tc.code == "" {
				require.Nil(t, err)
				assert.Equal(t, webpage.SnippetOutputData{Code: "two\nthree", Fence: "```", Filename: "a.ts", FirstLine: 2}, output.Data)
				return
			}
			assert.Equal(t, tc.code, err.Code())
		})
	}
}
