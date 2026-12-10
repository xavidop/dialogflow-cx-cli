// Package session defines the cxcli session commands.
package session

import (
	"context"

	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
	"google.golang.org/protobuf/proto"
)

// sessionCmd represents the session root command
var sessionCmd = cmdutils.NewGroupCmd("session", "Actions on session commands", "sessions", "s")

// sessionFlags are the flags that address a session. Unlike in the other
// commands, the session ID is optional in the commands that send a query:
// without it they start a new session.
func sessionFlags(sessionRequired bool) []cxpkg.Flag {
	flags := cxpkg.Session.Flags()
	for i, flag := range flags {
		if flag.Name == cxpkg.FlagSessionID && !sessionRequired {
			flags[i].Required = false
			flags[i].Usage = "Session ID. Default: a new session"
		}
	}
	return flags
}

// sessionValues returns the values of the session flags, with a new
// session ID when none is given.
func sessionValues(cmd *cobra.Command, flags []cxpkg.Flag) cxpkg.Values {
	values := cmdutils.Values(cmd, flags)
	if values[cxpkg.FlagSessionID] == "" {
		values[cxpkg.FlagSessionID] = uuid.NewString()
		global.Log.Infof("Session ID: %s", values[cxpkg.FlagSessionID])
	}
	return values
}

// addQueryFlags adds the flags that describe the query of a user.
func addQueryFlags(cmd *cobra.Command) {
	cmd.Flags().StringP("text", "t", "", "Text input")
	cmd.Flags().String("event", "", "Event input: the name of the event to trigger")
	cmd.Flags().String("dtmf", "", "DTMF input: the digits the user pressed")
	cmd.Flags().String("intent", "", "Intent input: the name of the intent to trigger")
	cmd.Flags().String("audio", "", "Audio input: the audio file with the user utterance")
	cmd.MarkFlagsOneRequired("text", "event", "dtmf", "intent", "audio")
	cmd.MarkFlagsMutuallyExclusive("text", "event", "dtmf", "intent", "audio")

	cmd.Flags().String("audio-encoding", "linear-16", "Encoding of the audio file. Possible values: linear-16, flac, mulaw, amr, amr-wb, ogg-opus, speex-with-header-byte or alaw. Default: linear-16 (optional)")
	cmd.Flags().Int32("sample-rate", 16000, "Sample rate in hertz of the audio file. Default: 16000 (optional)")
	cmdutils.AddLocaleFlag(cmd, "input")
	cmd.Flags().String("query-params", "", "JSON or YAML file with the query parameters, in the format of the Dialogflow CX API (optional)")
}

// query reads the query the flags describe.
func query(cmd *cobra.Command) (cxpkg.SessionQuery, error) {
	query := cxpkg.SessionQuery{}
	query.Text, _ = cmd.Flags().GetString("text")
	query.Event, _ = cmd.Flags().GetString("event")
	query.DTMF, _ = cmd.Flags().GetString("dtmf")
	query.Intent, _ = cmd.Flags().GetString("intent")
	query.AudioFile, _ = cmd.Flags().GetString("audio")
	query.AudioEncoding, _ = cmd.Flags().GetString("audio-encoding")
	query.SampleRateHertz, _ = cmd.Flags().GetInt32("sample-rate")
	query.LanguageCode, _ = cmd.Flags().GetString(cmdutils.FlagLocale)

	if file, _ := cmd.Flags().GetString("query-params"); file != "" {
		query.Params = &cxpb.QueryParameters{}
		if err := cmdutils.ReadMessage(file, query.Params); err != nil {
			return query, err
		}
	}
	return query, nil
}

func newDetectIntentCmd() *cobra.Command {
	flags := sessionFlags(false)
	cmd := &cobra.Command{
		Use:     "detect-intent",
		Aliases: []string{"detect", "di"},
		Short:   "send a query to an agent and show its answer",
		Long: `Send a query to an agent and show its answer.

The query is a text, an event, DTMF digits, an intent or an audio file.
Pass the session ID of a previous query to continue its conversation.

With --stream the partial responses are shown as they arrive. An audio
query is then streamed to the agent, and the interim speech recognition
results are shown too.`,
		Args: cobra.NoArgs,
		Run: cmdutils.Run(func(cmd *cobra.Command, _ []string) error {
			query, err := query(cmd)
			if err != nil {
				return err
			}
			values := sessionValues(cmd, flags)

			if stream, _ := cmd.Flags().GetBool("stream"); stream {
				return cxpkg.SessionStreamDetectIntent(context.Background(), values, query, func(response proto.Message) error {
					return cmdutils.PrintMessage(cmd.OutOrStdout(), response)
				})
			}

			response, err := cxpkg.SessionDetectIntent(context.Background(), values, query)
			if err != nil {
				return err
			}
			return cmdutils.PrintMessage(cmd.OutOrStdout(), response)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	addQueryFlags(cmd)
	cmd.Flags().Bool("stream", false, "Show the partial responses as they arrive (optional)")
	return cmd
}

func newMatchIntentCmd() *cobra.Command {
	flags := sessionFlags(false)
	cmd := &cobra.Command{
		Use:     "match-intent",
		Aliases: []string{"match", "mi"},
		Short:   "show the intents that match a query, without changing the session",
		Args:    cobra.NoArgs,
		Run: cmdutils.Run(func(cmd *cobra.Command, _ []string) error {
			query, err := query(cmd)
			if err != nil {
				return err
			}

			response, err := cxpkg.SessionMatchIntent(context.Background(), sessionValues(cmd, flags), query)
			if err != nil {
				return err
			}
			return cmdutils.PrintMessage(cmd.OutOrStdout(), response)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	addQueryFlags(cmd)
	return cmd
}

func newFulfillIntentCmd() *cobra.Command {
	flags := sessionFlags(false)
	cmd := &cobra.Command{
		Use:     "fulfill-intent",
		Aliases: []string{"fulfill", "fi"},
		Short:   "match a query and fulfill its best match",
		Long: `Match a query and fulfill its best match.

The query is matched as in the match-intent command. Then its best match is
fulfilled, which updates the session.`,
		Args: cobra.NoArgs,
		Run: cmdutils.Run(func(cmd *cobra.Command, _ []string) error {
			query, err := query(cmd)
			if err != nil {
				return err
			}

			response, err := cxpkg.SessionFulfillIntent(context.Background(), sessionValues(cmd, flags), query)
			if err != nil {
				return err
			}
			return cmdutils.PrintMessage(cmd.OutOrStdout(), response)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	addQueryFlags(cmd)
	return cmd
}

func newSubmitAnswerFeedbackCmd() *cobra.Command {
	flags := sessionFlags(true)
	cmd := &cobra.Command{
		Use:     "submit-answer-feedback",
		Aliases: []string{"feedback", "saf"},
		Short:   "submit the feedback of a user on an answer of the agent",
		Args:    cobra.NoArgs,
		Run: cmdutils.Run(func(cmd *cobra.Command, _ []string) error {
			feedback := cxpkg.AnswerFeedback{}
			feedback.ResponseID, _ = cmd.Flags().GetString("response-id")
			feedback.Rating, _ = cmd.Flags().GetString("rating")
			feedback.ReasonLabels, _ = cmd.Flags().GetStringSlice("reason-labels")
			feedback.Feedback, _ = cmd.Flags().GetString("feedback")
			feedback.CustomRating, _ = cmd.Flags().GetString("custom-rating")

			response, err := cxpkg.SubmitAnswerFeedback(context.Background(), cmdutils.Values(cmd, flags), feedback)
			if err != nil {
				return err
			}
			global.Log.Infof("Answer feedback submitted")
			return cmdutils.PrintMessage(cmd.OutOrStdout(), response)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmd.Flags().String("response-id", "", "ID of the response the feedback is about. It is the responseId of a detect-intent answer (required)")
	cmdutils.MarkRequired(cmd, "response-id")
	cmd.Flags().String("rating", "", "Rating of the answer. Possible values: thumbs-up or thumbs-down (required)")
	cmdutils.MarkRequired(cmd, "rating")
	cmd.Flags().StringSlice("reason-labels", []string{}, "Labels of the reason of the rating, comma separated (optional)")
	cmd.Flags().String("feedback", "", "Text that explains the rating (optional)")
	cmd.Flags().String("custom-rating", "", "Rating in your own terms (optional)")
	return cmd
}

func init() {
	sessionCmd.AddCommand(newDetectIntentCmd(), newMatchIntentCmd(), newFulfillIntentCmd(), newSubmitAnswerFeedbackCmd())
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(sessionCmd)
}
