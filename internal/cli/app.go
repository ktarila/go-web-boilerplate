// Package cli is the command line, as bin/console is: one file per command,
// named after it (db_migrate.go is db:migrate). To add a command, write its file and add a
// line to commands below.
//
// Commands call the same modules as the API, never SQL, so business rules and
// the audit log apply to both.
package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"os/user"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/style"
)

// commands is every command, in the order the list shows them.
func commands(a *App) []*cobra.Command {
	return []*cobra.Command{
		serveCmd(a),
		workerCmd(a),
		doctorCmd(a),
		openapiDumpCmd(a),
		projectInitCmd(a),
		featureNewCmd(a),
		importNewCmd(a),
		gotenbergAddCmd(a),
		socialAddCmd(a),
		versionCmd(a),

		dbMigrateCmd(a),
		dbStatusCmd(a),
		dbRollbackCmd(a),
		dbSeedCmd(a),
		dbResetCmd(a),

		userCreateAdminCmd(a),
		userCreateCmd(a),
		userListCmd(a),
		userShowCmd(a),
		userAddRoleCmd(a),
		userRemoveRoleCmd(a),
		userActivateCmd(a),
		userDeactivateCmd(a),
		userResetPasswordCmd(a),

		workflowDumpCmd(a),

		settingListCmd(a),
		settingSetCmd(a),
		settingResetCmd(a),

		jobListCmd(a),
		jobRunCmd(a),
		jobRetryCmd(a),
		mailListCmd(a),
		mailTestCmd(a),
		mailRetryCmd(a),

		storageAddCmd(a),
		storageCheckCmd(a),
		storageSaveCmd(a),
		storageSweepCmd(a),

		cmsSeedCmd(a),

		// make import adds a command above this line.

		auditSearchCmd(a),
		auditExportCmd(a),
		livePingCmd(a),
		logsTestCmd(a),
	}
}

// groups heads the list of commands; a command's group is the part of its
// name before the colon, and General when that is not a group.
var groups = []cobra.Group{
	{ID: "general", Title: "General"},
	{ID: "db", Title: "Database"},
	{ID: "user", Title: "Users"},
	{ID: "workflow", Title: "Workflows"},
	{ID: "setting", Title: "Settings"},
	{ID: "job", Title: "Background jobs"},
	{ID: "mail", Title: "Email"},
	{ID: "storage", Title: "Files"},
	{ID: "cms", Title: "Website"},
	{ID: "import", Title: "Imports"},
	{ID: "audit", Title: "Audit log"},
	{ID: "live", Title: "Live updates"},
}

// App is what commands share.
type App struct {
	Version string
	In      io.Reader
	Out     io.Writer
	Err     io.Writer

	json    bool
	yes     bool
	verbose bool
	trace   bool
	config  *config.Config
	lines   *bufio.Reader
	stopped <-chan struct{} // closed by Ctrl-C
}

// Main runs the command line and returns the exit code.
func Main(version string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a := &App{Version: version, In: os.Stdin, Out: os.Stdout, Err: os.Stderr}
	return a.Run(ctx, os.Args[1:])
}

// Run runs one command and returns the exit code.
func (a *App) Run(ctx context.Context, args []string) int {
	a.stopped = ctx.Done()
	root := &cobra.Command{
		Use:           "app",
		Short:         "The web server, the worker and every command",
		Version:       a.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetArgs(args)
	root.SetIn(a.In)
	root.SetOut(a.Out)
	root.SetErr(a.Err)
	root.CompletionOptions.HiddenDefaultCmd = true
	root.PersistentFlags().BoolVar(&a.json, "json", false, "print JSON, for scripts")
	root.PersistentFlags().BoolVarP(&a.yes, "yes", "y", false, "do not ask for confirmation")
	root.PersistentFlags().BoolVarP(&a.verbose, "verbose", "v", false, "log more")
	root.PersistentFlags().BoolVar(
		&a.trace,
		"trace",
		false,
		"print which methods and queries ran, with their files and times",
	)
	for _, g := range groups {
		root.AddGroup(&g)
	}
	for _, c := range commands(a) {
		c.GroupID = "general"
		if group, _, _ := strings.Cut(c.Name(), ":"); root.ContainsGroup(group) {
			c.GroupID = group
		}
		a.traced(c)
		if c.Args == nil {
			c.Args = cobra.NoArgs
		}
		root.AddCommand(c)
	}
	if paint := a.paint(); paint {
		root.SetUsageTemplate(usage(root.UsageTemplate(), paint))
	}
	if err := root.ExecuteContext(ctx); err != nil {
		paint, mark := a.errPaint(), ""
		if paint {
			mark = "✗ "
		}
		fmt.Fprintln(a.Err, paint.Red(mark+"Error: ")+err.Error())
		return 1
	}
	return 0
}

// usage is cobra's list of commands and options, with its headings and names painted.
func usage(template string, paint style.Paint) string {
	for _, heading := range []string{
		"Usage:",
		"Aliases:",
		"Examples:",
		"Available Commands:",
		"Additional Commands:",
		"Flags:",
		"Global Flags:",
		"{{.Title}}",
	} {
		template = strings.ReplaceAll(template, heading, paint.Bold(heading))
	}
	name := "{{rpad .Name .NamePadding }}"
	return strings.ReplaceAll(template, name, paint.Cyan(name))
}

// Config reads the configuration once, when a command first needs it, so
// that version, help and openapi:dump run without any.
func (a *App) Config() (*config.Config, error) {
	if a.config == nil {
		c, err := config.Load()
		if err != nil {
			return nil, err
		}
		a.config = c
	}
	return a.config, nil
}

// with runs a command that needs the app's modules.
func (a *App) with(ctx context.Context, do func(*app.App) error) error {
	cfg, err := a.Config()
	if err != nil {
		return err
	}
	level := slog.LevelWarn
	if a.verbose {
		level = slog.LevelDebug
	}
	modules, err := app.Open(
		ctx,
		cfg,
		slog.New(slog.NewTextHandler(a.Err, &slog.HandlerOptions{Level: level})),
	)
	if err != nil {
		return err
	}
	defer modules.Close()
	return do(modules)
}

// Actor is who the audit log names for what a command changes.
func (a *App) Actor() domain.Actor {
	name := "unknown"
	if u, err := user.Current(); err == nil && u.Username != "" {
		name = u.Username
	}
	return domain.Command(name)
}
