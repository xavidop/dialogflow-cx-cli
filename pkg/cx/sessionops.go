package cx

import (
	"context"
	"errors"
	"io"
	"os"

	cx "cloud.google.com/go/dialogflow/cx/apiv3beta1"
	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

const (
	// defaultSampleRateHertz is the sample rate of the audio inputs when
	// none is given. It is the one the profilers have always used.
	defaultSampleRateHertz = 16000
	// audioChunkSize is the size of the audio chunks sent in a stream.
	audioChunkSize = 4096
	// audioEncodingPrefix is the prefix shared by the audio encoding names.
	audioEncodingPrefix = "AUDIO_ENCODING_"
)

// SessionQuery is one query of a user to an agent. Exactly one of Text,
// Event, DTMF, Intent and AudioFile is set.
type SessionQuery struct {
	Text      string
	Event     string
	DTMF      string
	Intent    string
	AudioFile string

	// AudioEncoding is the encoding of the audio file, for example
	// linear-16. It defaults to linear-16.
	AudioEncoding string
	// SampleRateHertz is the sample rate of the audio file. It defaults
	// to 16000.
	SampleRateHertz int32
	// LanguageCode is the language of the query. It defaults to the
	// default language of the agent.
	LanguageCode string
	// Params are the optional parameters of the query.
	Params *cxpb.QueryParameters
}

// audioConfig returns the audio configuration of the query.
func (q SessionQuery) audioConfig() (*cxpb.InputAudioConfig, error) {
	encoding := cxpb.AudioEncoding_AUDIO_ENCODING_LINEAR_16
	if q.AudioEncoding != "" {
		parsed, err := parsePrefixedEnum[cxpb.AudioEncoding](cxpb.AudioEncoding_value, audioEncodingPrefix, q.AudioEncoding, "audio encoding")
		if err != nil {
			return nil, err
		}
		encoding = parsed
	}

	sampleRate := q.SampleRateHertz
	if sampleRate == 0 {
		sampleRate = defaultSampleRateHertz
	}
	return &cxpb.InputAudioConfig{AudioEncoding: encoding, SampleRateHertz: sampleRate}, nil
}

// input builds the query input. With withAudio false, an audio input only
// carries its configuration, as the first message of an audio stream does.
func (q SessionQuery) input(ctx context.Context, v Values, withAudio bool) (*cxpb.QueryInput, error) {
	inputs := 0
	for _, value := range []string{q.Text, q.Event, q.DTMF, q.Intent, q.AudioFile} {
		if value != "" {
			inputs++
		}
	}
	if inputs != 1 {
		return nil, errors.New("exactly one input is required: text, event, dtmf, intent or audio")
	}

	input := &cxpb.QueryInput{LanguageCode: q.LanguageCode}
	if input.LanguageCode == "" {
		agent, err := Agents.Lookup(ctx, v, v[FlagAgentName], Options{})
		if err != nil {
			return nil, err
		}
		input.LanguageCode = agent.GetDefaultLanguageCode()
	}

	switch {
	case q.Text != "":
		input.Input = &cxpb.QueryInput_Text{Text: &cxpb.TextInput{Text: q.Text}}
	case q.Event != "":
		input.Input = &cxpb.QueryInput_Event{Event: &cxpb.EventInput{Event: q.Event}}
	case q.DTMF != "":
		input.Input = &cxpb.QueryInput_Dtmf{Dtmf: &cxpb.DtmfInput{Digits: q.DTMF}}
	case q.Intent != "":
		intent, err := Intents.Name(ctx, v, q.Intent)
		if err != nil {
			return nil, err
		}
		input.Input = &cxpb.QueryInput_Intent{Intent: &cxpb.IntentInput{Intent: intent}}
	default:
		config, err := q.audioConfig()
		if err != nil {
			return nil, err
		}
		audio := &cxpb.AudioInput{Config: config}
		if withAudio {
			if audio.Audio, err = os.ReadFile(q.AudioFile); err != nil {
				return nil, err
			}
		}
		input.Input = &cxpb.QueryInput_Audio{Audio: audio}
	}
	return input, nil
}

// withSession creates the sessions client, resolves the session the flag
// values address and calls fn with both.
func withSession[R any](ctx context.Context, v Values, fn func(c *cx.SessionsClient, session string) (R, error)) (R, error) {
	var zero R

	c, err := cx.NewSessionsClient(ctx, clientOptions(v[FlagLocationID])...)
	if err != nil {
		return zero, err
	}
	defer c.Close()

	session, err := Session.Resolve(ctx, v)
	if err != nil {
		return zero, err
	}
	return fn(c, session)
}

// SessionDetectIntent sends a query to the agent and returns its answer.
func SessionDetectIntent(ctx context.Context, v Values, query SessionQuery) (*cxpb.DetectIntentResponse, error) {
	input, err := query.input(ctx, v, true)
	if err != nil {
		return nil, err
	}

	return withSession(ctx, v, func(c *cx.SessionsClient, session string) (*cxpb.DetectIntentResponse, error) {
		return c.DetectIntent(ctx, &cxpb.DetectIntentRequest{
			Session:     session,
			QueryInput:  input,
			QueryParams: query.Params,
		})
	})
}

// SessionStreamDetectIntent sends a query to the agent and calls
// onResponse with every response of the stream, the partial ones included.
// An audio query is streamed to the agent in chunks, and its responses
// include the interim speech recognition results.
func SessionStreamDetectIntent(ctx context.Context, v Values, query SessionQuery, onResponse func(proto.Message) error) error {
	if query.AudioFile != "" {
		return streamAudio(ctx, v, query, onResponse)
	}

	input, err := query.input(ctx, v, true)
	if err != nil {
		return err
	}

	_, err = withSession(ctx, v, func(c *cx.SessionsClient, session string) (struct{}, error) {
		stream, err := c.ServerStreamingDetectIntent(ctx, &cxpb.DetectIntentRequest{
			Session:     session,
			QueryInput:  input,
			QueryParams: query.Params,
		})
		if err != nil {
			return struct{}{}, err
		}

		for {
			response, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				return struct{}{}, nil
			}
			if err != nil {
				return struct{}{}, err
			}
			if err := onResponse(response); err != nil {
				return struct{}{}, err
			}
		}
	})
	return err
}

// streamAudio sends an audio query over a bidirectional stream.
func streamAudio(ctx context.Context, v Values, query SessionQuery, onResponse func(proto.Message) error) error {
	config, err := query.input(ctx, v, false)
	if err != nil {
		return err
	}
	audio, err := os.ReadFile(query.AudioFile)
	if err != nil {
		return err
	}

	_, err = withSession(ctx, v, func(c *cx.SessionsClient, session string) (struct{}, error) {
		stream, err := c.StreamingDetectIntent(ctx)
		if err != nil {
			return struct{}{}, err
		}

		// The first message configures the stream and the next ones carry
		// the audio.
		if err := stream.Send(&cxpb.StreamingDetectIntentRequest{
			Session:               session,
			QueryInput:            config,
			QueryParams:           query.Params,
			EnablePartialResponse: true,
		}); err != nil {
			return struct{}{}, err
		}
		for start := 0; start < len(audio); start += audioChunkSize {
			end := min(start+audioChunkSize, len(audio))
			if err := stream.Send(&cxpb.StreamingDetectIntentRequest{
				QueryInput: &cxpb.QueryInput{
					Input: &cxpb.QueryInput_Audio{Audio: &cxpb.AudioInput{Audio: audio[start:end]}},
				},
			}); err != nil {
				return struct{}{}, err
			}
		}
		if err := stream.CloseSend(); err != nil {
			return struct{}{}, err
		}

		for {
			response, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				return struct{}{}, nil
			}
			if err != nil {
				return struct{}{}, err
			}
			if err := onResponse(response); err != nil {
				return struct{}{}, err
			}
		}
	})
	return err
}

// matchIntentRequest builds the request shared by match and fulfill intent.
func matchIntentRequest(ctx context.Context, v Values, session string, query SessionQuery) (*cxpb.MatchIntentRequest, error) {
	input, err := query.input(ctx, v, true)
	if err != nil {
		return nil, err
	}
	return &cxpb.MatchIntentRequest{Session: session, QueryInput: input, QueryParams: query.Params}, nil
}

// SessionMatchIntent returns the intents that match a query, without
// changing the state of the session.
func SessionMatchIntent(ctx context.Context, v Values, query SessionQuery) (*cxpb.MatchIntentResponse, error) {
	return withSession(ctx, v, func(c *cx.SessionsClient, session string) (*cxpb.MatchIntentResponse, error) {
		request, err := matchIntentRequest(ctx, v, session, query)
		if err != nil {
			return nil, err
		}
		return c.MatchIntent(ctx, request)
	})
}

// SessionFulfillIntent matches a query and fulfills its best match, which
// updates the state of the session.
func SessionFulfillIntent(ctx context.Context, v Values, query SessionQuery) (*cxpb.FulfillIntentResponse, error) {
	return withSession(ctx, v, func(c *cx.SessionsClient, session string) (*cxpb.FulfillIntentResponse, error) {
		request, err := matchIntentRequest(ctx, v, session, query)
		if err != nil {
			return nil, err
		}
		matched, err := c.MatchIntent(ctx, request)
		if err != nil {
			return nil, err
		}
		if len(matched.GetMatches()) == 0 {
			return nil, errors.New("the query does not match anything")
		}

		return c.FulfillIntent(ctx, &cxpb.FulfillIntentRequest{
			MatchIntentRequest: request,
			Match:              matched.GetMatches()[0],
		})
	})
}

// AnswerFeedback is the feedback of a user on an answer of the agent.
type AnswerFeedback struct {
	// ResponseID is the ID of the response the feedback is about.
	ResponseID string
	// Rating is thumbs-up or thumbs-down.
	Rating string
	// ReasonLabels are the optional labels of the reason of the rating.
	ReasonLabels []string
	// Feedback is the optional text of the reason of the rating.
	Feedback string
	// CustomRating is an optional rating in the terms of the caller.
	CustomRating string
}

// SubmitAnswerFeedback stores the feedback of a user on an answer.
func SubmitAnswerFeedback(ctx context.Context, v Values, feedback AnswerFeedback) (*cxpb.AnswerFeedback, error) {
	rating, err := parseEnum[cxpb.AnswerFeedback_Rating](cxpb.AnswerFeedback_Rating_value, feedback.Rating, "rating")
	if err != nil {
		return nil, err
	}

	answerFeedback := &cxpb.AnswerFeedback{Rating: rating, CustomRating: feedback.CustomRating}
	if len(feedback.ReasonLabels) > 0 || feedback.Feedback != "" {
		answerFeedback.RatingReason = &cxpb.AnswerFeedback_RatingReason{
			ReasonLabels: feedback.ReasonLabels,
			Feedback:     feedback.Feedback,
		}
	}

	return withSession(ctx, v, func(c *cx.SessionsClient, session string) (*cxpb.AnswerFeedback, error) {
		return c.SubmitAnswerFeedback(ctx, &cxpb.SubmitAnswerFeedbackRequest{
			Session:        session,
			ResponseId:     feedback.ResponseID,
			AnswerFeedback: answerFeedback,
			UpdateMask:     &fieldmaskpb.FieldMask{Paths: PopulatedPaths(answerFeedback)},
		})
	})
}
