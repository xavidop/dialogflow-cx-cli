// Package cx wraps the clients of the Dialogflow CX API.
package cx

import (
	"context"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// Names of the flags that address a resource. They are shared by every
// command so that a resource is always addressed in the same way.
const (
	FlagProjectID   = "project-id"
	FlagLocationID  = "location-id"
	FlagAgentName   = "agent-name"
	FlagFlowName    = "flow-name"
	FlagStartFlow   = "start-flow"
	FlagEnvironment = "environment"
	FlagPlaybook    = "playbook-name"
	FlagTool        = "tool-name"
	FlagTestCase    = "test-case"
	FlagSessionID   = "session-id"
)

// resourceNamePrefix is how every full resource name starts. An identifier
// with this prefix is used as is instead of being looked up.
const resourceNamePrefix = "projects/"

// Flag describes a command line flag that is needed to address a resource.
type Flag struct {
	Name      string
	Shorthand string
	Usage     string
	Required  bool
}

// Values holds the values of the flags that address a resource, keyed by
// flag name.
type Values map[string]string

// Options are the optional settings shared by the standard operations.
type Options struct {
	// LanguageCode selects the language of the language dependent fields.
	LanguageCode string
	// Force deletes the resource together with the references to it.
	Force bool
}

// Container is anything a resource can live in: a location, an agent, a
// flow, and so on.
type Container interface {
	// Flags returns the flags needed to address the container.
	Flags() []Flag
	// Resolve returns the full resource name of the container.
	Resolve(ctx context.Context, v Values) (string, error)
}

// Message is a Dialogflow CX resource.
type Message interface {
	proto.Message
	GetName() string
}

// Closer is implemented by every Dialogflow CX client.
type Closer interface {
	Close() error
}

// Iterator is implemented by the iterators the list calls return.
type Iterator[T any] interface {
	Next() (T, error)
}

// Resource describes a Dialogflow CX resource: where it lives and how the
// standard operations are called on it. An operation the API does not
// offer is left nil.
type Resource[C Closer, T Message] struct {
	// Kind is the name of the resource in messages, for example "page".
	Kind string
	// Collection is the resource name segment, for example "pages".
	Collection string
	// Parent is the container the resource lives in.
	Parent Container
	// Flag addresses the resource when it is the parent of another one.
	Flag Flag
	// ByID is set for resources without a display name. Their identifier
	// is the last segment of the resource name.
	ByID bool
	// Localized is set when the operations accept a language code.
	Localized bool
	// Forceable is set when delete accepts the force option.
	Forceable bool

	NewClient func(ctx context.Context, opts ...option.ClientOption) (C, error)
	List      func(ctx context.Context, c C, parent string, o Options) Iterator[T]
	Get       func(ctx context.Context, c C, name string, o Options) (T, error)
	Create    func(ctx context.Context, c C, parent string, msg T, o Options) (T, error)
	Update    func(ctx context.Context, c C, msg T, mask *fieldmaskpb.FieldMask, o Options) (T, error)
	Delete    func(ctx context.Context, c C, name string, o Options) error
}

// testClientOptions replaces the client options in tests.
var testClientOptions []option.ClientOption

// clientOptions returns the options every Dialogflow CX client is created
// with: the regional endpoint and, when given, the credentials file.
func clientOptions(locationID string) []option.ClientOption {
	if testClientOptions != nil {
		return testClientOptions
	}

	if locationID == "" {
		locationID = "global"
	}
	opts := []option.ClientOption{
		option.WithEndpoint(fmt.Sprintf("%s-dialogflow.googleapis.com:443", locationID)),
	}
	if global.Credentials != "" {
		opts = append(opts, option.WithAuthCredentialsFile(global.CredentialsType, global.Credentials))
	}
	return opts
}

// Location is the container of the resources that live directly in a
// project location, such as agents and security settings.
var Location Container = locationContainer{}

type locationContainer struct{}

func (locationContainer) Flags() []Flag {
	return []Flag{
		{Name: FlagProjectID, Shorthand: "p", Usage: "Dialogflow CX Project ID", Required: true},
		{Name: FlagLocationID, Shorthand: "l", Usage: "Dialogflow CX Location ID of the Project", Required: true},
	}
}

func (locationContainer) Resolve(_ context.Context, v Values) (string, error) {
	if v[FlagProjectID] == "" || v[FlagLocationID] == "" {
		return "", errors.New("project id and location id are required")
	}
	return fmt.Sprintf("projects/%s/locations/%s", v[FlagProjectID], v[FlagLocationID]), nil
}

// Project is the container of the locations of a project.
var Project Container = projectContainer{}

type projectContainer struct{}

func (projectContainer) Flags() []Flag {
	return []Flag{
		{Name: FlagProjectID, Shorthand: "p", Usage: "Dialogflow CX Project ID", Required: true},
		{Name: FlagLocationID, Shorthand: "l", Usage: "Dialogflow CX Location ID whose endpoint is called. Default: global"},
	}
}

func (projectContainer) Resolve(_ context.Context, v Values) (string, error) {
	if v[FlagProjectID] == "" {
		return "", errors.New("project id is required")
	}
	return "projects/" + v[FlagProjectID], nil
}

// Flags returns the flags needed to address the resource as a container:
// the flags of its parent and its own.
func (r *Resource[C, T]) Flags() []Flag {
	return append(r.Parent.Flags(), r.Flag)
}

// Resolve returns the full name of the resource the flag values address.
func (r *Resource[C, T]) Resolve(ctx context.Context, v Values) (string, error) {
	return r.Name(ctx, v, v[r.Flag.Name])
}

// As returns the resource addressed by another flag. It is used where a
// command already has an established name for the flag.
func (r *Resource[C, T]) As(flag Flag) *Resource[C, T] {
	aliased := *r
	aliased.Flag = flag
	return &aliased
}

// Either returns a container that is the inner one when its flag is set and
// its parent otherwise. It is used for resources that can live at two
// levels, such as transition route groups (agent or flow).
func Either[C Closer, T Message](inner *Resource[C, T]) Container {
	return eitherContainer[C, T]{inner: inner}
}

type eitherContainer[C Closer, T Message] struct {
	inner *Resource[C, T]
}

func (e eitherContainer[C, T]) Flags() []Flag {
	optional := e.inner.Flag
	optional.Required = false
	return append(e.inner.Parent.Flags(), optional)
}

func (e eitherContainer[C, T]) Resolve(ctx context.Context, v Values) (string, error) {
	if v[e.inner.Flag.Name] == "" {
		return e.inner.Parent.Resolve(ctx, v)
	}
	return e.inner.Resolve(ctx, v)
}

// client creates the client of the resource for the location in v.
func (r *Resource[C, T]) client(ctx context.Context, v Values) (C, error) {
	return r.NewClient(ctx, clientOptions(v[FlagLocationID])...)
}

// find returns the full resource name of the resource identified by id
// under parent. The id is a display name, an ID or a full resource name.
func (r *Resource[C, T]) find(ctx context.Context, c C, parent, id string) (string, error) {
	if id == "" {
		return "", fmt.Errorf("%s name is required", r.Kind)
	}
	if strings.HasPrefix(id, resourceNamePrefix) {
		return id, nil
	}
	if r.ByID || r.List == nil {
		return parent + "/" + r.Collection + "/" + id, nil
	}

	it := r.List(ctx, c, parent, Options{})
	for {
		item, err := it.Next()
		if errors.Is(err, iterator.Done) {
			return "", fmt.Errorf("%s %q not found", r.Kind, id)
		}
		if err != nil {
			return "", err
		}
		if DisplayName(item) == id || path.Base(item.GetName()) == id {
			return item.GetName(), nil
		}
	}
}

// WithParent creates the client of the resource, resolves the parent the
// flag values address and calls fn with both.
func WithParent[C Closer, T Message, R any](ctx context.Context, r *Resource[C, T], v Values, fn func(c C, parent string) (R, error)) (R, error) {
	var zero R

	c, err := r.client(ctx, v)
	if err != nil {
		return zero, err
	}
	defer c.Close()

	parent, err := r.Parent.Resolve(ctx, v)
	if err != nil {
		return zero, err
	}
	return fn(c, parent)
}

// WithResource creates the client of the resource, resolves the name of
// the resource identified by id and calls fn with both.
func WithResource[C Closer, T Message, R any](ctx context.Context, r *Resource[C, T], v Values, id string, fn func(c C, name string) (R, error)) (R, error) {
	var zero R

	if strings.HasPrefix(id, resourceNamePrefix) {
		c, err := r.client(ctx, v)
		if err != nil {
			return zero, err
		}
		defer c.Close()
		return fn(c, id)
	}

	return WithParent(ctx, r, v, func(c C, parent string) (R, error) {
		name, err := r.find(ctx, c, parent, id)
		if err != nil {
			return zero, err
		}
		return fn(c, name)
	})
}

// Name returns the full resource name of the resource identified by id.
func (r *Resource[C, T]) Name(ctx context.Context, v Values, id string) (string, error) {
	// A full resource name needs neither a client nor a lookup.
	if strings.HasPrefix(id, resourceNamePrefix) {
		return id, nil
	}
	return WithResource(ctx, r, v, id, func(_ C, name string) (string, error) {
		return name, nil
	})
}

// Names returns the full resource names of the resources identified by ids.
func (r *Resource[C, T]) Names(ctx context.Context, v Values, ids []string) ([]string, error) {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		name, err := r.Name(ctx, v, id)
		if err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, nil
}

// ListAll returns every resource in the parent the flag values address.
func (r *Resource[C, T]) ListAll(ctx context.Context, v Values, o Options) ([]T, error) {
	return WithParent(ctx, r, v, func(c C, parent string) ([]T, error) {
		return Collect(r.List(ctx, c, parent, o))
	})
}

// Lookup returns the resource identified by id.
func (r *Resource[C, T]) Lookup(ctx context.Context, v Values, id string, o Options) (T, error) {
	return WithResource(ctx, r, v, id, func(c C, name string) (T, error) {
		return r.Get(ctx, c, name, o)
	})
}

// CreateIn creates msg in the parent the flag values address.
func (r *Resource[C, T]) CreateIn(ctx context.Context, v Values, msg T, o Options) (T, error) {
	return WithParent(ctx, r, v, func(c C, parent string) (T, error) {
		return r.Create(ctx, c, parent, msg, o)
	})
}

// UpdateByID updates the resource identified by id with the fields of msg
// that paths names. Without paths, the fields set in msg are updated.
func (r *Resource[C, T]) UpdateByID(ctx context.Context, v Values, id string, msg T, paths []string, o Options) (T, error) {
	return WithResource(ctx, r, v, id, func(c C, name string) (T, error) {
		SetStringField(msg, "name", name)
		if len(paths) == 0 {
			paths = PopulatedPaths(msg)
		}
		return r.Update(ctx, c, msg, &fieldmaskpb.FieldMask{Paths: paths}, o)
	})
}

// DeleteByID deletes the resource identified by id.
func (r *Resource[C, T]) DeleteByID(ctx context.Context, v Values, id string, o Options) error {
	_, err := WithResource(ctx, r, v, id, func(c C, name string) (struct{}, error) {
		return struct{}{}, r.Delete(ctx, c, name, o)
	})
	return err
}

// Collect reads an iterator to its end.
func Collect[T any](it Iterator[T]) ([]T, error) {
	var items []T
	for {
		item, err := it.Next()
		if errors.Is(err, iterator.Done) {
			return items, nil
		}
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
}

// DisplayName returns the display name of a resource, or an empty string
// when the resource does not have one.
func DisplayName(msg proto.Message) string {
	if named, ok := msg.(interface{ GetDisplayName() string }); ok {
		return named.GetDisplayName()
	}
	return ""
}

// SetStringField sets a string field of msg and reports whether msg has it.
func SetStringField(msg proto.Message, field, value string) bool {
	reflected := msg.ProtoReflect()
	descriptor := reflected.Descriptor().Fields().ByName(protoreflect.Name(field))
	if descriptor == nil || descriptor.Kind() != protoreflect.StringKind || descriptor.IsList() {
		return false
	}
	reflected.Set(descriptor, protoreflect.ValueOfString(value))
	return true
}

// PopulatedPaths returns the field mask paths of the fields set in msg,
// leaving out the resource name, which is never updated.
func PopulatedPaths(msg proto.Message) []string {
	var paths []string
	msg.ProtoReflect().Range(func(fd protoreflect.FieldDescriptor, _ protoreflect.Value) bool {
		if fd.Name() != "name" {
			paths = append(paths, string(fd.Name()))
		}
		return true
	})
	sort.Strings(paths)
	return paths
}

// Session is the container of the resources that live in a session. The
// session belongs to the agent or, when an environment is given, to that
// environment of the agent.
var Session Container = sessionContainer{}

type sessionContainer struct{}

func (sessionContainer) Flags() []Flag {
	return append(Either(Environments).Flags(),
		Flag{Name: FlagSessionID, Usage: "Session ID", Required: true},
	)
}

func (sessionContainer) Resolve(ctx context.Context, v Values) (string, error) {
	if v[FlagSessionID] == "" {
		return "", errors.New("session id is required")
	}
	parent, err := Either(Environments).Resolve(ctx, v)
	if err != nil {
		return "", err
	}
	return parent + "/sessions/" + v[FlagSessionID], nil
}
