package main

import (
	"context"
	"fmt"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/config"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/store"
)

func runUser(ctx context.Context, cfg config.Config, args []string, sys system) error {
	if len(args) == 0 || args[0] != "create" {
		return fmt.Errorf(`%w: user: expected "create"`, errUsage)
	}
	flags := newFlagSet("user create")
	username := flags.String("username", "", "name to log in with")
	admin := flags.Bool("admin", false, "allow access to the admin pages")
	if err := parseFlags(flags, args[1:]); err != nil {
		return err
	}
	if *username == "" {
		return fmt.Errorf("%w: user create: --username is required", errUsage)
	}

	// The password is not a flag: other programs can see those, and the shell
	// saves them in its history.
	password, err := readNewPassword(ctx, sys.stdin, sys.stderr)
	if err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	role := auth.RoleUser
	if *admin {
		role = auth.RoleAdmin
	}
	user, err := createUser(ctx, cfg.DBPath, sys.passwordCost, auth.Registration{
		Username: *username,
		Password: password,
		Role:     role,
		Language: i18n.Languages[0],
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(sys.stdout, "Created %s account %q\n", user.Role, user.Username)
	return nil
}

func createUser(ctx context.Context, dbPath string, passwordCost int, registration auth.Registration) (auth.User, error) {
	db, err := store.Open(ctx, dbPath)
	if err != nil {
		return auth.User{}, err
	}
	defer db.Close()

	service, err := auth.NewService(db, passwordCost)
	if err != nil {
		return auth.User{}, err
	}
	return service.Register(ctx, registration)
}
