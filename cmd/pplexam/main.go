// Command pplexam runs the PPL exam preparation app and its maintenance tasks.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/config"
)

const usage = `Usage: pplexam <command>

Commands:
  serve               start the web server
  import [--dry-run]  load the questions from the content folder;
                      with --dry-run, only check them
  user create --username NAME [--admin]
                      create an account; asks for the password,
                      or reads it from standard input
  backup [--keep N]   copy the database to the folder "backups" next to it;
                      with --keep, delete all but the newest N copies
  healthcheck         exit with status 0 if the local server is healthy
`

var errUsage = errors.New("invalid usage")

// system is the program's connection to the outside world. Tests replace it.
type system struct {
	lookupEnv func(string) (string, bool)
	stdin     io.Reader
	stdout    io.Writer
	stderr    io.Writer

	passwordCost int // see auth.NewService
}

func main() {
	// Ctrl+C sends SIGINT; "docker stop" sends SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sys := system{
		lookupEnv:    os.LookupEnv,
		stdin:        os.Stdin,
		stdout:       os.Stdout,
		stderr:       os.Stderr,
		passwordCost: auth.DefaultPasswordCost,
	}
	if err := run(ctx, os.Args[1:], sys); err != nil {
		fmt.Fprintln(os.Stderr, "pplexam:", err)
		if errors.Is(err, errUsage) {
			fmt.Fprint(os.Stderr, "\n", usage)
		}
		os.Exit(1)
	}
}

// run is main without the global state, so tests can call it directly.
func run(ctx context.Context, args []string, sys system) error {
	if len(args) == 0 {
		return fmt.Errorf("%w: missing command", errUsage)
	}
	cfg, err := config.Load(sys.lookupEnv)
	if err != nil {
		return fmt.Errorf("invalid configuration:\n%w", err)
	}

	command, args := args[0], args[1:]
	switch command {
	case "serve":
		return runServe(ctx, cfg, args, sys)
	case "import":
		return runImport(ctx, cfg, args, sys.stdout)
	case "user":
		return runUser(ctx, cfg, args, sys)
	case "backup":
		return runBackup(ctx, cfg, args, sys.stdout)
	case "healthcheck":
		return runHealthcheck(ctx, cfg, args)
	default:
		return fmt.Errorf("%w: unknown command %q", errUsage, command)
	}
}

// newFlagSet returns a silent flag set; main prints errors and usage itself.
func newFlagSet(command string) *flag.FlagSet {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

// parseFlags reads the flags and refuses any other argument.
func parseFlags(flags *flag.FlagSet, args []string) error {
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %s: %w", errUsage, flags.Name(), err)
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("%w: %s: unexpected argument %q", errUsage, flags.Name(), flags.Arg(0))
	}
	return nil
}
