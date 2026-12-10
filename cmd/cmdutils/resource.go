package cmdutils

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// Names of the flags shared by the resource commands.
const (
	FlagLocale     = "locale"
	FlagFile       = "file"
	FlagUpdateMask = "update-mask"
	FlagForce      = "force"
)

// Run adapts a function that returns an error to a cobra Run function. An
// error is logged and ends the process with exit code 1, as in every other
// command.
func Run(fn func(cmd *cobra.Command, args []string) error) func(*cobra.Command, []string) {
	return func(cmd *cobra.Command, args []string) {
		if err := fn(cmd, args); err != nil {
			global.Log.Errorf("%s", err.Error())
			os.Exit(1)
		}
	}
}

// NewGroupCmd returns a command that only groups subcommands and shows its
// help when it is called without one.
func NewGroupCmd(use, short string, aliases ...string) *cobra.Command {
	return &cobra.Command{
		Use:     use,
		Aliases: aliases,
		Short:   short,
		Args:    cobra.NoArgs,
		Run: Run(func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		}),
	}
}

// AddFlags adds the flags that address a resource to a command.
func AddFlags(cmd *cobra.Command, flags []cxpkg.Flag) {
	for _, flag := range flags {
		if flag.Required {
			cmd.Flags().StringP(flag.Name, flag.Shorthand, "", flag.Usage+" (required)")
			MarkRequired(cmd, flag.Name)
		} else {
			cmd.Flags().StringP(flag.Name, flag.Shorthand, "", flag.Usage+" (optional)")
		}
	}
}

// MarkRequired marks a flag as required.
func MarkRequired(cmd *cobra.Command, name string) {
	if err := cmd.MarkFlagRequired(name); err != nil {
		panic(err)
	}
}

// Values returns the values of the flags that address a resource.
func Values(cmd *cobra.Command, flags []cxpkg.Flag) cxpkg.Values {
	values := cxpkg.Values{}
	for _, flag := range flags {
		values[flag.Name], _ = cmd.Flags().GetString(flag.Name)
	}
	return values
}

// AddLocaleFlag adds the optional flag that selects the language of the
// language dependent fields.
func AddLocaleFlag(cmd *cobra.Command, kind string) {
	cmd.Flags().StringP(FlagLocale, "e", "", fmt.Sprintf("Locale of the %s. Default: agent locale (optional)", kind))
}

// AddFileFlag adds the required flag that names the file with the resource.
func AddFileFlag(cmd *cobra.Command, kind string) {
	cmd.Flags().StringP(FlagFile, "f", "", fmt.Sprintf("JSON or YAML file with the %s, in the format of the Dialogflow CX API. Use - to read the standard input (required)", kind))
	MarkRequired(cmd, FlagFile)
}

// AddUpdateMaskFlag adds the optional flag that names the fields to update.
func AddUpdateMaskFlag(cmd *cobra.Command) {
	cmd.Flags().StringSliceP(FlagUpdateMask, "m", []string{}, "Fields to update, comma separated. Example: display_name,description. Default: the fields set in the file (optional)")
}

// AddResourceCommands adds to parent the standard commands the resource
// supports: list, get, create, update and delete.
func AddResourceCommands[C cxpkg.Closer, T cxpkg.Message](parent *cobra.Command, r *cxpkg.Resource[C, T]) {
	if r.List != nil {
		parent.AddCommand(newListCmd(r))
	}
	if r.Get != nil {
		parent.AddCommand(newGetCmd(r))
	}
	if r.Create != nil {
		parent.AddCommand(newCreateCmd(r))
	}
	if r.Update != nil {
		parent.AddCommand(newUpdateCmd(r))
	}
	if r.Delete != nil {
		parent.AddCommand(newDeleteCmd(r))
	}
}

func newListCmd[C cxpkg.Closer, T cxpkg.Message](r *cxpkg.Resource[C, T]) *cobra.Command {
	flags := r.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls", "l"},
		Short:   "list the " + Plural(r.Kind),
		Args:    cobra.NoArgs,
		Run: Run(func(cmd *cobra.Command, _ []string) error {
			items, err := r.ListAll(context.Background(), Values(cmd, flags), options(cmd))
			if err != nil {
				return err
			}
			return PrintMessages(cmd.OutOrStdout(), items)
		}),
	}

	AddFlags(cmd, flags)
	if r.Localized {
		AddLocaleFlag(cmd, r.Kind)
	}
	return cmd
}

func newGetCmd[C cxpkg.Closer, T cxpkg.Message](r *cxpkg.Resource[C, T]) *cobra.Command {
	flags := r.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "get [name]",
		Aliases: []string{"g", "describe"},
		Short:   "get " + WithArticle(r.Kind),
		Args:    cobra.ExactArgs(1),
		Run: Run(func(cmd *cobra.Command, args []string) error {
			item, err := r.Lookup(context.Background(), Values(cmd, flags), args[0], options(cmd))
			if err != nil {
				return err
			}
			return PrintMessage(cmd.OutOrStdout(), item)
		}),
	}

	AddFlags(cmd, flags)
	if r.Localized {
		AddLocaleFlag(cmd, r.Kind)
	}
	return cmd
}

func newCreateCmd[C cxpkg.Closer, T cxpkg.Message](r *cxpkg.Resource[C, T]) *cobra.Command {
	flags := r.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "create [name]",
		Aliases: []string{"creates", "c"},
		Short:   "create " + WithArticle(r.Kind) + " from a file",
		Long: fmt.Sprintf(`Create %s from a JSON or YAML file.

The file describes the %s in the format of the Dialogflow CX API. When a
name is given, it replaces the display name set in the file.`, WithArticle(r.Kind), r.Kind),
		Args: cobra.MaximumNArgs(1),
		Run: Run(func(cmd *cobra.Command, args []string) error {
			msg, err := readResource[T](cmd)
			if err != nil {
				return err
			}
			if len(args) == 1 && !cxpkg.SetStringField(msg, "display_name", args[0]) {
				return fmt.Errorf("%s does not have a display name, remove the name argument", WithArticle(r.Kind))
			}

			created, err := r.CreateIn(context.Background(), Values(cmd, flags), msg, options(cmd))
			if err != nil {
				return err
			}
			global.Log.Infof("%s created with id: %v", Title(r.Kind), created.GetName())
			return nil
		}),
	}

	AddFlags(cmd, flags)
	AddFileFlag(cmd, r.Kind)
	if r.Localized {
		AddLocaleFlag(cmd, r.Kind)
	}
	return cmd
}

func newUpdateCmd[C cxpkg.Closer, T cxpkg.Message](r *cxpkg.Resource[C, T]) *cobra.Command {
	flags := r.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "update [name]",
		Aliases: []string{"updates", "u"},
		Short:   "update " + WithArticle(r.Kind) + " from a file",
		Long: fmt.Sprintf(`Update %s from a JSON or YAML file.

The file describes the %s in the format of the Dialogflow CX API. Only the
fields set in the file are updated, unless --update-mask names the fields
to update. Use --update-mask to clear a field or to set it to its default
value (false, 0 or an empty text).`, WithArticle(r.Kind), r.Kind),
		Args: cobra.ExactArgs(1),
		Run: Run(func(cmd *cobra.Command, args []string) error {
			msg, err := readResource[T](cmd)
			if err != nil {
				return err
			}
			mask, _ := cmd.Flags().GetStringSlice(FlagUpdateMask)

			if _, err := r.UpdateByID(context.Background(), Values(cmd, flags), args[0], msg, mask, options(cmd)); err != nil {
				return err
			}
			global.Log.Infof("%s updated", Title(r.Kind))
			return nil
		}),
	}

	AddFlags(cmd, flags)
	AddFileFlag(cmd, r.Kind)
	AddUpdateMaskFlag(cmd)
	if r.Localized {
		AddLocaleFlag(cmd, r.Kind)
	}
	return cmd
}

func newDeleteCmd[C cxpkg.Closer, T cxpkg.Message](r *cxpkg.Resource[C, T]) *cobra.Command {
	flags := r.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "delete [name]...",
		Aliases: []string{"deletes", "d", "del", "remove"},
		Short:   "delete one or more " + Plural(r.Kind),
		Args:    cobra.MinimumNArgs(1),
		Run: Run(func(cmd *cobra.Command, args []string) error {
			for _, name := range args {
				if err := r.DeleteByID(context.Background(), Values(cmd, flags), name, options(cmd)); err != nil {
					return err
				}
				global.Log.Infof("%s deleted: %s", Title(r.Kind), name)
			}
			return nil
		}),
	}

	AddFlags(cmd, flags)
	if r.Forceable {
		cmd.Flags().Bool(FlagForce, false, fmt.Sprintf("Forces to delete the %s and the references to it (optional)", r.Kind))
	}
	return cmd
}

// options reads the optional settings of the standard operations. A flag a
// command does not have reads as its zero value.
func options(cmd *cobra.Command) cxpkg.Options {
	locale, _ := cmd.Flags().GetString(FlagLocale)
	force, _ := cmd.Flags().GetBool(FlagForce)
	return cxpkg.Options{LanguageCode: locale, Force: force}
}

// readResource reads the resource in the file the --file flag names.
func readResource[T cxpkg.Message](cmd *cobra.Command) (T, error) {
	var zero T
	msg := zero.ProtoReflect().New().Interface().(T)

	file, _ := cmd.Flags().GetString(FlagFile)
	if err := ReadMessage(file, msg); err != nil {
		return zero, err
	}
	return msg, nil
}

// Plural returns the plural of a resource kind.
func Plural(kind string) string {
	if strings.HasSuffix(kind, "s") {
		return kind
	}
	return kind + "s"
}

// WithArticle returns a resource kind with its indefinite article.
func WithArticle(kind string) string {
	switch {
	case strings.HasSuffix(kind, "s"):
		return kind
	case strings.ContainsRune("aeiou", rune(kind[0])):
		return "an " + kind
	default:
		return "a " + kind
	}
}

// Title returns a resource kind with its first letter in upper case.
func Title(kind string) string {
	return strings.ToUpper(kind[:1]) + kind[1:]
}
