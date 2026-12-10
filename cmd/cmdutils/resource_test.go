package cmdutils

import (
	"bytes"
	"context"
	"reflect"
	"testing"

	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	"github.com/spf13/cobra"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

const testParent = "projects/p/locations/l/agents/a/flows/f"

// fakeClient stands for an API client in the commands under test.
type fakeClient struct{}

func (fakeClient) Close() error { return nil }

// fakeParent is a container addressed by a single required flag.
type fakeParent struct{}

func (fakeParent) Flags() []cxpkg.Flag {
	return []cxpkg.Flag{{Name: "flow-name", Usage: "Flow name", Required: true}}
}

func (fakeParent) Resolve(_ context.Context, v cxpkg.Values) (string, error) {
	return "projects/p/locations/l/agents/a/flows/" + v["flow-name"], nil
}

type sliceIterator struct{ pages []*cxpb.Page }

func (it *sliceIterator) Next() (*cxpb.Page, error) {
	if len(it.pages) == 0 {
		return nil, iterator.Done
	}
	page := it.pages[0]
	it.pages = it.pages[1:]
	return page, nil
}

// calls records what the commands asked the API to do.
type calls struct {
	listed  []cxpkg.Options
	created *cxpb.Page
	updated *cxpb.Page
	mask    []string
	deleted []string
	options cxpkg.Options
}

// newPagesCmd returns a command group with the standard commands of an
// in-memory page resource.
func newPagesCmd(recorded *calls) *cobra.Command {
	existing := &cxpb.Page{Name: testParent + "/pages/1", DisplayName: "my-page"}

	resource := &cxpkg.Resource[fakeClient, *cxpb.Page]{
		Kind:       "page",
		Collection: "pages",
		Parent:     fakeParent{},
		Localized:  true,
		Forceable:  true,
		NewClient: func(context.Context, ...option.ClientOption) (fakeClient, error) {
			return fakeClient{}, nil
		},
		List: func(_ context.Context, _ fakeClient, _ string, o cxpkg.Options) cxpkg.Iterator[*cxpb.Page] {
			recorded.listed = append(recorded.listed, o)
			return &sliceIterator{pages: []*cxpb.Page{existing}}
		},
		Get: func(_ context.Context, _ fakeClient, _ string, o cxpkg.Options) (*cxpb.Page, error) {
			recorded.options = o
			return existing, nil
		},
		Create: func(_ context.Context, _ fakeClient, parent string, page *cxpb.Page, o cxpkg.Options) (*cxpb.Page, error) {
			recorded.created, recorded.options = page, o
			return &cxpb.Page{Name: parent + "/pages/2"}, nil
		},
		Update: func(_ context.Context, _ fakeClient, page *cxpb.Page, mask *fieldmaskpb.FieldMask, o cxpkg.Options) (*cxpb.Page, error) {
			recorded.updated, recorded.mask, recorded.options = page, mask.GetPaths(), o
			return page, nil
		},
		Delete: func(_ context.Context, _ fakeClient, name string, o cxpkg.Options) error {
			recorded.deleted, recorded.options = append(recorded.deleted, name), o
			return nil
		},
	}

	group := NewGroupCmd("page", "Actions on page commands")
	AddResourceCommands(group, resource)
	return group
}

// run executes the page commands with the arguments and returns the output.
func run(t *testing.T, recorded *calls, args ...string) string {
	t.Helper()
	setOutput(t, "text")
	PreRun("test")

	var output bytes.Buffer
	command := newPagesCmd(recorded)
	command.SetOut(&output)
	command.SetErr(&output)
	command.SetArgs(args)
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	return output.String()
}

func TestListCommand(t *testing.T) {
	recorded := &calls{}

	output := run(t, recorded, "list", "--flow-name", "f", "--locale", "fr")

	want := "DISPLAY NAME  NAME\nmy-page       " + testParent + "/pages/1\n"
	if output != want {
		t.Errorf("got:\n%s\nwant:\n%s", output, want)
	}
	if len(recorded.listed) != 1 || recorded.listed[0].LanguageCode != "fr" {
		t.Errorf("unexpected list calls: %+v", recorded.listed)
	}
}

func TestGetCommand(t *testing.T) {
	recorded := &calls{}

	output := run(t, recorded, "get", "my-page", "--flow-name", "f")

	want := "displayName: my-page\nname: " + testParent + "/pages/1\n"
	if output != want {
		t.Errorf("got:\n%s\nwant:\n%s", output, want)
	}
}

func TestCreateCommand(t *testing.T) {
	file := writeFile(t, "page.yaml", "displayName: from-file\ndescription: described\n")

	t.Run("display name from the file", func(t *testing.T) {
		recorded := &calls{}

		run(t, recorded, "create", "--flow-name", "f", "--file", file, "--locale", "en")

		if recorded.created.GetDisplayName() != "from-file" || recorded.created.GetDescription() != "described" {
			t.Errorf("unexpected page created: %v", recorded.created)
		}
		if recorded.options.LanguageCode != "en" {
			t.Errorf("got language %q, want en", recorded.options.LanguageCode)
		}
	})

	t.Run("display name from the argument", func(t *testing.T) {
		recorded := &calls{}

		run(t, recorded, "create", "from-argument", "--flow-name", "f", "--file", file)

		if recorded.created.GetDisplayName() != "from-argument" {
			t.Errorf("got display name %q, want from-argument", recorded.created.GetDisplayName())
		}
	})
}

func TestUpdateCommand(t *testing.T) {
	file := writeFile(t, "page.yaml", "displayName: renamed\ndescription: described\n")

	t.Run("updates the fields set in the file", func(t *testing.T) {
		recorded := &calls{}

		run(t, recorded, "update", "my-page", "--flow-name", "f", "--file", file)

		if recorded.updated.GetName() != testParent+"/pages/1" {
			t.Errorf("updated %q, want the page found by its display name", recorded.updated.GetName())
		}
		if want := []string{"description", "display_name"}; !reflect.DeepEqual(recorded.mask, want) {
			t.Errorf("got update mask %v, want %v", recorded.mask, want)
		}
	})

	t.Run("updates the fields of the update mask", func(t *testing.T) {
		recorded := &calls{}

		run(t, recorded, "update", "my-page", "--flow-name", "f", "--file", file, "--update-mask", "description,advanced_settings")

		if want := []string{"description", "advanced_settings"}; !reflect.DeepEqual(recorded.mask, want) {
			t.Errorf("got update mask %v, want %v", recorded.mask, want)
		}
	})
}

func TestDeleteCommand(t *testing.T) {
	recorded := &calls{}

	// One page by its display name and another by its full resource name.
	run(t, recorded, "delete", "my-page", testParent+"/pages/2", "--flow-name", "f", "--force")

	want := []string{testParent + "/pages/1", testParent + "/pages/2"}
	if !reflect.DeepEqual(recorded.deleted, want) {
		t.Errorf("deleted %v, want %v", recorded.deleted, want)
	}
	if !recorded.options.Force {
		t.Error("the force option was not passed")
	}
}
