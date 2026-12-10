package cx

import (
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	longrunningpb "cloud.google.com/go/longrunning/autogen/longrunningpb"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/emptypb"
)

const (
	testLocation = "projects/my-project/locations/us-central1"
	testAgent    = testLocation + "/agents/agent-id"
	testFlow     = testAgent + "/flows/flow-id"
	testPage     = testFlow + "/pages/page-id"
	testIntent   = testAgent + "/intents/intent-id"
)

// fakeServer is an in-memory Dialogflow CX API with one agent, one flow,
// one page and one intent. It records the requests it receives.
type fakeServer struct {
	cxpb.UnimplementedAgentsServer
	cxpb.UnimplementedFlowsServer
	cxpb.UnimplementedPagesServer
	cxpb.UnimplementedIntentsServer
	cxpb.UnimplementedEnvironmentsServer
	cxpb.UnimplementedTransitionRouteGroupsServer
	cxpb.UnimplementedTestCasesServer
	cxpb.UnimplementedSessionsServer

	requests []proto.Message
	// audioChunks are the audio chunks received over the audio stream.
	audioChunks [][]byte
}

func (s *fakeServer) record(request proto.Message) {
	s.requests = append(s.requests, request)
}

// last returns the last request of the type of T.
func last[T proto.Message](t *testing.T, s *fakeServer) T {
	t.Helper()
	for i := len(s.requests) - 1; i >= 0; i-- {
		if request, ok := s.requests[i].(T); ok {
			return request
		}
	}
	var zero T
	t.Fatalf("no %T request received", zero)
	return zero
}

// count returns the number of requests of the type of T.
func count[T proto.Message](s *fakeServer) int {
	total := 0
	for _, request := range s.requests {
		if _, ok := request.(T); ok {
			total++
		}
	}
	return total
}

func (s *fakeServer) ListAgents(_ context.Context, request *cxpb.ListAgentsRequest) (*cxpb.ListAgentsResponse, error) {
	s.record(request)
	return &cxpb.ListAgentsResponse{Agents: []*cxpb.Agent{
		{Name: testLocation + "/agents/other-id", DisplayName: "other-agent", DefaultLanguageCode: "es"},
		{Name: testAgent, DisplayName: "my-agent", DefaultLanguageCode: "en"},
	}}, nil
}

func (s *fakeServer) GetAgent(_ context.Context, request *cxpb.GetAgentRequest) (*cxpb.Agent, error) {
	s.record(request)
	return &cxpb.Agent{Name: request.GetName(), DisplayName: "my-agent", DefaultLanguageCode: "en"}, nil
}

func (s *fakeServer) ListFlows(_ context.Context, request *cxpb.ListFlowsRequest) (*cxpb.ListFlowsResponse, error) {
	s.record(request)
	return &cxpb.ListFlowsResponse{Flows: []*cxpb.Flow{{Name: testFlow, DisplayName: "my-flow"}}}, nil
}

func (s *fakeServer) ExportFlow(_ context.Context, request *cxpb.ExportFlowRequest) (*longrunningpb.Operation, error) {
	s.record(request)
	response, err := anypb.New(&cxpb.ExportFlowResponse{
		Flow: &cxpb.ExportFlowResponse_FlowContent{FlowContent: []byte("flow-content")},
	})
	if err != nil {
		return nil, err
	}
	return &longrunningpb.Operation{
		Name:   testLocation + "/operations/operation-id",
		Done:   true,
		Result: &longrunningpb.Operation_Response{Response: response},
	}, nil
}

func (s *fakeServer) ListPages(_ context.Context, request *cxpb.ListPagesRequest) (*cxpb.ListPagesResponse, error) {
	s.record(request)
	return &cxpb.ListPagesResponse{Pages: []*cxpb.Page{
		{Name: testFlow + "/pages/other-id", DisplayName: "other-page"},
		{Name: testPage, DisplayName: "my-page"},
	}}, nil
}

func (s *fakeServer) GetPage(_ context.Context, request *cxpb.GetPageRequest) (*cxpb.Page, error) {
	s.record(request)
	if request.GetName() != testPage {
		return nil, status.Error(codes.NotFound, "page not found")
	}
	return &cxpb.Page{Name: testPage, DisplayName: "my-page"}, nil
}

func (s *fakeServer) CreatePage(_ context.Context, request *cxpb.CreatePageRequest) (*cxpb.Page, error) {
	s.record(request)
	created := proto.Clone(request.GetPage()).(*cxpb.Page)
	created.Name = request.GetParent() + "/pages/new-id"
	return created, nil
}

func (s *fakeServer) UpdatePage(_ context.Context, request *cxpb.UpdatePageRequest) (*cxpb.Page, error) {
	s.record(request)
	return request.GetPage(), nil
}

func (s *fakeServer) DeletePage(_ context.Context, request *cxpb.DeletePageRequest) (*emptypb.Empty, error) {
	s.record(request)
	return &emptypb.Empty{}, nil
}

func (s *fakeServer) ListIntents(_ context.Context, request *cxpb.ListIntentsRequest) (*cxpb.ListIntentsResponse, error) {
	s.record(request)
	return &cxpb.ListIntentsResponse{Intents: []*cxpb.Intent{{Name: testIntent, DisplayName: "my-intent"}}}, nil
}

func (s *fakeServer) ExportIntents(_ context.Context, request *cxpb.ExportIntentsRequest) (*longrunningpb.Operation, error) {
	s.record(request)
	response, err := anypb.New(&cxpb.ExportIntentsResponse{
		Intents: &cxpb.ExportIntentsResponse_IntentsContent{
			IntentsContent: &cxpb.InlineDestination{Content: []byte("intents-content")},
		},
	})
	if err != nil {
		return nil, err
	}
	return &longrunningpb.Operation{
		Name:   testLocation + "/operations/operation-id",
		Done:   true,
		Result: &longrunningpb.Operation_Response{Response: response},
	}, nil
}

func (s *fakeServer) ListEnvironments(_ context.Context, request *cxpb.ListEnvironmentsRequest) (*cxpb.ListEnvironmentsResponse, error) {
	s.record(request)
	return &cxpb.ListEnvironmentsResponse{Environments: []*cxpb.Environment{
		{Name: testAgent + "/environments/environment-id", DisplayName: "staging"},
	}}, nil
}

func (s *fakeServer) ListTransitionRouteGroups(_ context.Context, request *cxpb.ListTransitionRouteGroupsRequest) (*cxpb.ListTransitionRouteGroupsResponse, error) {
	s.record(request)
	return &cxpb.ListTransitionRouteGroupsResponse{}, nil
}

func (s *fakeServer) BatchDeleteTestCases(_ context.Context, request *cxpb.BatchDeleteTestCasesRequest) (*emptypb.Empty, error) {
	s.record(request)
	return &emptypb.Empty{}, nil
}

func (s *fakeServer) DetectIntent(_ context.Context, request *cxpb.DetectIntentRequest) (*cxpb.DetectIntentResponse, error) {
	s.record(request)
	return &cxpb.DetectIntentResponse{ResponseId: "response-id"}, nil
}

func (s *fakeServer) ServerStreamingDetectIntent(request *cxpb.DetectIntentRequest, stream cxpb.Sessions_ServerStreamingDetectIntentServer) error {
	s.record(request)
	for _, id := range []string{"partial", "final"} {
		if err := stream.Send(&cxpb.DetectIntentResponse{ResponseId: id}); err != nil {
			return err
		}
	}
	return nil
}

func (s *fakeServer) StreamingDetectIntent(stream cxpb.Sessions_StreamingDetectIntentServer) error {
	for {
		request, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if request.GetSession() != "" {
			s.record(request)
			continue
		}
		s.audioChunks = append(s.audioChunks, request.GetQueryInput().GetAudio().GetAudio())
	}
	return stream.Send(&cxpb.StreamingDetectIntentResponse{
		Response: &cxpb.StreamingDetectIntentResponse_DetectIntentResponse{
			DetectIntentResponse: &cxpb.DetectIntentResponse{ResponseId: "final"},
		},
	})
}

func (s *fakeServer) MatchIntent(_ context.Context, request *cxpb.MatchIntentRequest) (*cxpb.MatchIntentResponse, error) {
	s.record(request)
	return &cxpb.MatchIntentResponse{Matches: []*cxpb.Match{
		{Intent: &cxpb.Intent{Name: testIntent}, Confidence: 0.9},
		{Confidence: 0.1},
	}}, nil
}

func (s *fakeServer) FulfillIntent(_ context.Context, request *cxpb.FulfillIntentRequest) (*cxpb.FulfillIntentResponse, error) {
	s.record(request)
	return &cxpb.FulfillIntentResponse{ResponseId: "fulfilled"}, nil
}

func (s *fakeServer) SubmitAnswerFeedback(_ context.Context, request *cxpb.SubmitAnswerFeedbackRequest) (*cxpb.AnswerFeedback, error) {
	s.record(request)
	return request.GetAnswerFeedback(), nil
}

// startFakeServer starts the fake API and points the clients at it.
func startFakeServer(t *testing.T) *fakeServer {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	fake := &fakeServer{}
	server := grpc.NewServer()
	cxpb.RegisterAgentsServer(server, fake)
	cxpb.RegisterFlowsServer(server, fake)
	cxpb.RegisterPagesServer(server, fake)
	cxpb.RegisterIntentsServer(server, fake)
	cxpb.RegisterEnvironmentsServer(server, fake)
	cxpb.RegisterTransitionRouteGroupsServer(server, fake)
	cxpb.RegisterTestCasesServer(server, fake)
	cxpb.RegisterSessionsServer(server, fake)
	go func() { _ = server.Serve(listener) }()

	testClientOptions = []option.ClientOption{
		option.WithEndpoint(listener.Addr().String()),
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())),
	}
	t.Cleanup(func() {
		testClientOptions = nil
		server.Stop()
	})
	return fake
}

// pageValues are the flag values that address the pages of the test flow
// by display names, as a user would.
func pageValues() Values {
	return Values{
		FlagProjectID:  "my-project",
		FlagLocationID: "us-central1",
		FlagAgentName:  "my-agent",
		FlagFlowName:   "my-flow",
	}
}

func agentValues() Values {
	return Values{FlagProjectID: "my-project", FlagLocationID: "us-central1", FlagAgentName: "my-agent"}
}

func TestListAllResolvesParentsByDisplayName(t *testing.T) {
	fake := startFakeServer(t)

	pages, err := Pages.ListAll(context.Background(), pageValues(), Options{LanguageCode: "fr"})
	if err != nil {
		t.Fatal(err)
	}

	if len(pages) != 2 {
		t.Fatalf("got %d pages, want 2", len(pages))
	}
	if got := last[*cxpb.ListAgentsRequest](t, fake).GetParent(); got != testLocation {
		t.Errorf("agents listed in %q, want %q", got, testLocation)
	}
	if got := last[*cxpb.ListFlowsRequest](t, fake).GetParent(); got != testAgent {
		t.Errorf("flows listed in %q, want %q", got, testAgent)
	}
	request := last[*cxpb.ListPagesRequest](t, fake)
	if request.GetParent() != testFlow || request.GetLanguageCode() != "fr" {
		t.Errorf("pages listed with parent %q and language %q, want %q and fr", request.GetParent(), request.GetLanguageCode(), testFlow)
	}
}

func TestLookup(t *testing.T) {
	tests := []struct {
		name string
		id   string
		// lists is the number of list calls needed to resolve the page.
		lists int
	}{
		{name: "display name", id: "my-page", lists: 3},
		{name: "id", id: "page-id", lists: 3},
		{name: "full resource name", id: testPage, lists: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := startFakeServer(t)

			page, err := Pages.Lookup(context.Background(), pageValues(), test.id, Options{})
			if err != nil {
				t.Fatal(err)
			}

			if page.GetName() != testPage {
				t.Errorf("got page %q, want %q", page.GetName(), testPage)
			}
			lists := count[*cxpb.ListAgentsRequest](fake) + count[*cxpb.ListFlowsRequest](fake) + count[*cxpb.ListPagesRequest](fake)
			if lists != test.lists {
				t.Errorf("got %d list calls, want %d", lists, test.lists)
			}
		})
	}
}

func TestLookupNotFound(t *testing.T) {
	startFakeServer(t)

	_, err := Pages.Lookup(context.Background(), pageValues(), "missing", Options{})
	if err == nil || !strings.Contains(err.Error(), `page "missing" not found`) {
		t.Errorf("got error %v, want page not found", err)
	}

	values := pageValues()
	values[FlagAgentName] = "missing-agent"
	_, err = Pages.Lookup(context.Background(), values, "my-page", Options{})
	if err == nil || !strings.Contains(err.Error(), `agent "missing-agent" not found`) {
		t.Errorf("got error %v, want agent not found", err)
	}
}

func TestParentAsFullResourceName(t *testing.T) {
	fake := startFakeServer(t)
	values := Values{FlagLocationID: "us-central1", FlagFlowName: testFlow}

	if _, err := Pages.ListAll(context.Background(), values, Options{}); err != nil {
		t.Fatal(err)
	}

	if count[*cxpb.ListAgentsRequest](fake)+count[*cxpb.ListFlowsRequest](fake) != 0 {
		t.Error("the parents of a full resource name were looked up")
	}
	if got := last[*cxpb.ListPagesRequest](t, fake).GetParent(); got != testFlow {
		t.Errorf("pages listed in %q, want %q", got, testFlow)
	}
}

func TestCreateIn(t *testing.T) {
	fake := startFakeServer(t)

	created, err := Pages.CreateIn(context.Background(), pageValues(), &cxpb.Page{DisplayName: "new-page"}, Options{LanguageCode: "en"})
	if err != nil {
		t.Fatal(err)
	}

	if want := testFlow + "/pages/new-id"; created.GetName() != want {
		t.Errorf("got page %q, want %q", created.GetName(), want)
	}
	request := last[*cxpb.CreatePageRequest](t, fake)
	if request.GetParent() != testFlow || request.GetPage().GetDisplayName() != "new-page" || request.GetLanguageCode() != "en" {
		t.Errorf("unexpected create request: %v", request)
	}
}

func TestUpdateByID(t *testing.T) {
	tests := []struct {
		name  string
		paths []string
		want  []string
	}{
		{name: "mask from the fields set in the message", want: []string{"description", "display_name"}},
		{name: "explicit mask", paths: []string{"description"}, want: []string{"description"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := startFakeServer(t)
			page := &cxpb.Page{DisplayName: "renamed", Description: "described"}

			if _, err := Pages.UpdateByID(context.Background(), pageValues(), "my-page", page, test.paths, Options{}); err != nil {
				t.Fatal(err)
			}

			request := last[*cxpb.UpdatePageRequest](t, fake)
			if request.GetPage().GetName() != testPage {
				t.Errorf("updated page %q, want %q", request.GetPage().GetName(), testPage)
			}
			if got := request.GetUpdateMask().GetPaths(); !reflect.DeepEqual(got, test.want) {
				t.Errorf("got update mask %v, want %v", got, test.want)
			}
		})
	}
}

func TestDeleteByID(t *testing.T) {
	fake := startFakeServer(t)

	if err := Pages.DeleteByID(context.Background(), pageValues(), "my-page", Options{Force: true}); err != nil {
		t.Fatal(err)
	}

	request := last[*cxpb.DeletePageRequest](t, fake)
	if request.GetName() != testPage || !request.GetForce() {
		t.Errorf("unexpected delete request: %v", request)
	}
}

func TestDeleteTestCaseUsesBatchDelete(t *testing.T) {
	fake := startFakeServer(t)
	testCase := testAgent + "/testCases/test-case-id"

	if err := TestCases.DeleteByID(context.Background(), agentValues(), testCase, Options{}); err != nil {
		t.Fatal(err)
	}

	request := last[*cxpb.BatchDeleteTestCasesRequest](t, fake)
	if request.GetParent() != testAgent || !reflect.DeepEqual(request.GetNames(), []string{testCase}) {
		t.Errorf("unexpected batch delete request: %v", request)
	}
}

func TestEitherContainer(t *testing.T) {
	tests := []struct {
		name string
		flow string
		want string
	}{
		{name: "agent level", want: testAgent},
		{name: "flow level", flow: "my-flow", want: testFlow},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := startFakeServer(t)
			values := agentValues()
			values[FlagFlowName] = test.flow

			if _, err := TransitionRouteGroups.ListAll(context.Background(), values, Options{}); err != nil {
				t.Fatal(err)
			}

			if got := last[*cxpb.ListTransitionRouteGroupsRequest](t, fake).GetParent(); got != test.want {
				t.Errorf("transition route groups listed in %q, want %q", got, test.want)
			}
		})
	}

	for _, flag := range TransitionRouteGroups.Parent.Flags() {
		if flag.Name == FlagFlowName && flag.Required {
			t.Error("the flow flag of a transition route group must be optional")
		}
	}
}

func TestSessionContainer(t *testing.T) {
	tests := []struct {
		name        string
		environment string
		want        string
	}{
		{name: "draft environment", want: testAgent + "/sessions/session-id"},
		{name: "named environment", environment: "staging", want: testAgent + "/environments/environment-id/sessions/session-id"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			startFakeServer(t)
			values := agentValues()
			values[FlagEnvironment] = test.environment
			values[FlagSessionID] = "session-id"

			got, err := Session.Resolve(context.Background(), values)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("got session %q, want %q", got, test.want)
			}
		})
	}
}

func TestExportFlowWaitsForTheOperation(t *testing.T) {
	fake := startFakeServer(t)

	content, err := ExportFlow(context.Background(), agentValues(), "my-flow", "", true)
	if err != nil {
		t.Fatal(err)
	}

	if string(content) != "flow-content" {
		t.Errorf("got content %q, want flow-content", content)
	}
	request := last[*cxpb.ExportFlowRequest](t, fake)
	if request.GetName() != testFlow || !request.GetIncludeReferencedFlows() {
		t.Errorf("unexpected export request: %v", request)
	}
}

func TestExportIntents(t *testing.T) {
	tests := []struct {
		name    string
		intents []string
		uri     string
	}{
		{name: "every intent to a file"},
		{name: "named intent to a file", intents: []string{"my-intent"}},
		{name: "to cloud storage", uri: "gs://bucket/intents.json"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := startFakeServer(t)

			if _, err := ExportIntents(context.Background(), agentValues(), test.intents, test.uri, "json"); err != nil {
				t.Fatal(err)
			}

			request := last[*cxpb.ExportIntentsRequest](t, fake)
			if !reflect.DeepEqual(request.GetIntents(), []string{testIntent}) {
				t.Errorf("exported intents %v, want %v", request.GetIntents(), []string{testIntent})
			}
			if request.GetDataFormat() != cxpb.ExportIntentsRequest_JSON {
				t.Errorf("got format %v, want JSON", request.GetDataFormat())
			}
			if request.GetIntentsUri() != test.uri || request.GetIntentsContentInline() != (test.uri == "") {
				t.Errorf("unexpected destination: %v", request)
			}
		})
	}
}

func TestParseEnum(t *testing.T) {
	format, err := parseEnum[cxpb.ExportAgentRequest_DataFormat](cxpb.ExportAgentRequest_DataFormat_value, "json", "export format")
	if err != nil || format != cxpb.ExportAgentRequest_JSON_PACKAGE {
		t.Errorf("got %v, %v, want JSON_PACKAGE", format, err)
	}

	coverage, err := parseEnum[cxpb.CalculateCoverageRequest_CoverageType](cxpb.CalculateCoverageRequest_CoverageType_value, "page-transition", "coverage type")
	if err != nil || coverage != cxpb.CalculateCoverageRequest_PAGE_TRANSITION {
		t.Errorf("got %v, %v, want PAGE_TRANSITION", coverage, err)
	}

	encoding, err := parsePrefixedEnum[cxpb.AudioEncoding](cxpb.AudioEncoding_value, audioEncodingPrefix, "ogg-opus", "audio encoding")
	if err != nil || encoding != cxpb.AudioEncoding_AUDIO_ENCODING_OGG_OPUS {
		t.Errorf("got %v, %v, want OGG_OPUS", encoding, err)
	}

	unspecified, err := parseEnum[cxpb.ImportFlowRequest_ImportOption](cxpb.ImportFlowRequest_ImportOption_value, "", "import option")
	if err != nil || unspecified != cxpb.ImportFlowRequest_IMPORT_OPTION_UNSPECIFIED {
		t.Errorf("got %v, %v, want the unspecified value", unspecified, err)
	}

	_, err = parseEnum[cxpb.ImportFlowRequest_ImportOption](cxpb.ImportFlowRequest_ImportOption_value, "wrong", "import option")
	if err == nil || !strings.Contains(err.Error(), "Possible values: fallback, keep") {
		t.Errorf("got error %v, want the possible values", err)
	}
}

func sessionValues() Values {
	values := agentValues()
	values[FlagSessionID] = "session-id"
	return values
}

func TestSessionDetectIntentDefaultsToTheAgentLanguage(t *testing.T) {
	fake := startFakeServer(t)

	response, err := SessionDetectIntent(context.Background(), sessionValues(), SessionQuery{Text: "hi"})
	if err != nil {
		t.Fatal(err)
	}

	if response.GetResponseId() != "response-id" {
		t.Errorf("got response %q, want response-id", response.GetResponseId())
	}
	request := last[*cxpb.DetectIntentRequest](t, fake)
	if want := testAgent + "/sessions/session-id"; request.GetSession() != want {
		t.Errorf("got session %q, want %q", request.GetSession(), want)
	}
	if request.GetQueryInput().GetText().GetText() != "hi" || request.GetQueryInput().GetLanguageCode() != "en" {
		t.Errorf("unexpected query input: %v", request.GetQueryInput())
	}
}

func TestSessionQueryNeedsExactlyOneInput(t *testing.T) {
	startFakeServer(t)

	for _, query := range []SessionQuery{{}, {Text: "hi", Event: "welcome"}} {
		if _, err := SessionDetectIntent(context.Background(), sessionValues(), query); err == nil {
			t.Errorf("query %+v was accepted, want an error", query)
		}
	}
}

func TestSessionIntentInputIsResolved(t *testing.T) {
	fake := startFakeServer(t)

	if _, err := SessionMatchIntent(context.Background(), sessionValues(), SessionQuery{Intent: "my-intent", LanguageCode: "en"}); err != nil {
		t.Fatal(err)
	}

	if got := last[*cxpb.MatchIntentRequest](t, fake).GetQueryInput().GetIntent().GetIntent(); got != testIntent {
		t.Errorf("got intent %q, want %q", got, testIntent)
	}
}

func TestSessionStreamDetectIntentText(t *testing.T) {
	startFakeServer(t)

	var responses []string
	err := SessionStreamDetectIntent(context.Background(), sessionValues(), SessionQuery{Text: "hi", LanguageCode: "en"}, func(response proto.Message) error {
		responses = append(responses, response.(*cxpb.DetectIntentResponse).GetResponseId())
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{"partial", "final"}; !reflect.DeepEqual(responses, want) {
		t.Errorf("got responses %v, want %v", responses, want)
	}
}

func TestSessionStreamDetectIntentAudio(t *testing.T) {
	fake := startFakeServer(t)
	audio := make([]byte, audioChunkSize*2+10)
	for i := range audio {
		audio[i] = byte(i)
	}
	audioFile := filepath.Join(t.TempDir(), "hi.wav")
	if err := os.WriteFile(audioFile, audio, 0o600); err != nil {
		t.Fatal(err)
	}

	responses := 0
	err := SessionStreamDetectIntent(context.Background(), sessionValues(), SessionQuery{AudioFile: audioFile, LanguageCode: "en", AudioEncoding: "flac", SampleRateHertz: 8000}, func(proto.Message) error {
		responses++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if responses != 1 {
		t.Errorf("got %d responses, want 1", responses)
	}
	config := last[*cxpb.StreamingDetectIntentRequest](t, fake)
	audioConfig := config.GetQueryInput().GetAudio().GetConfig()
	if audioConfig.GetAudioEncoding() != cxpb.AudioEncoding_AUDIO_ENCODING_FLAC || audioConfig.GetSampleRateHertz() != 8000 {
		t.Errorf("unexpected audio config: %v", audioConfig)
	}
	if len(config.GetQueryInput().GetAudio().GetAudio()) != 0 {
		t.Error("the first message of the stream carries audio")
	}
	if len(fake.audioChunks) != 3 {
		t.Fatalf("got %d audio chunks, want 3", len(fake.audioChunks))
	}
	var received []byte
	for _, chunk := range fake.audioChunks {
		received = append(received, chunk...)
	}
	if !reflect.DeepEqual(received, audio) {
		t.Error("the audio received differs from the audio file")
	}
}

func TestSessionFulfillIntentFulfillsTheBestMatch(t *testing.T) {
	fake := startFakeServer(t)

	response, err := SessionFulfillIntent(context.Background(), sessionValues(), SessionQuery{Text: "hi", LanguageCode: "en"})
	if err != nil {
		t.Fatal(err)
	}

	if response.GetResponseId() != "fulfilled" {
		t.Errorf("got response %q, want fulfilled", response.GetResponseId())
	}
	request := last[*cxpb.FulfillIntentRequest](t, fake)
	if request.GetMatch().GetIntent().GetName() != testIntent {
		t.Errorf("fulfilled match %v, want the best one", request.GetMatch())
	}
	if request.GetMatchIntentRequest().GetQueryInput().GetText().GetText() != "hi" {
		t.Errorf("unexpected match intent request: %v", request.GetMatchIntentRequest())
	}
}

func TestSubmitAnswerFeedback(t *testing.T) {
	fake := startFakeServer(t)

	_, err := SubmitAnswerFeedback(context.Background(), sessionValues(), AnswerFeedback{
		ResponseID:   "response-id",
		Rating:       "thumbs-down",
		ReasonLabels: []string{"wrong"},
	})
	if err != nil {
		t.Fatal(err)
	}

	request := last[*cxpb.SubmitAnswerFeedbackRequest](t, fake)
	if request.GetResponseId() != "response-id" || request.GetAnswerFeedback().GetRating() != cxpb.AnswerFeedback_THUMBS_DOWN {
		t.Errorf("unexpected feedback request: %v", request)
	}
	if want := []string{"rating", "rating_reason"}; !reflect.DeepEqual(request.GetUpdateMask().GetPaths(), want) {
		t.Errorf("got update mask %v, want %v", request.GetUpdateMask().GetPaths(), want)
	}
}

func TestSetStringField(t *testing.T) {
	page := &cxpb.Page{}
	if !SetStringField(page, "display_name", "renamed") || page.GetDisplayName() != "renamed" {
		t.Errorf("display name not set: %v", page)
	}
	if SetStringField(&cxpb.SessionEntityType{}, "display_name", "renamed") {
		t.Error("a display name was set on a message without one")
	}
}
