package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// readNewPassword asks a person twice, without showing what they type. When
// the input is not a terminal, it reads one line, for use in scripts.
func readNewPassword(ctx context.Context, stdin io.Reader, prompts io.Writer) (string, error) {
	file, ok := stdin.(*os.File)
	if !ok || !term.IsTerminal(int(file.Fd())) {
		return readLine(stdin)
	}

	password, err := promptHidden(ctx, file, prompts, "Password: ")
	if err != nil {
		return "", err
	}
	repeated, err := promptHidden(ctx, file, prompts, "Repeat password: ")
	if err != nil {
		return "", err
	}
	if password != repeated {
		return "", errors.New("the two passwords are different")
	}
	return password, nil
}

func readLine(r io.Reader) (string, error) {
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// promptHidden reads a line without echo. Reading a terminal cannot be
// interrupted, so it happens in a goroutine; on Ctrl+C we stop waiting for it
// and make typed text visible again.
func promptHidden(ctx context.Context, terminal *os.File, prompts io.Writer, prompt string) (string, error) {
	fd := int(terminal.Fd())
	visible, err := term.GetState(fd)
	if err != nil {
		return "", err
	}
	fmt.Fprint(prompts, prompt)
	defer fmt.Fprintln(prompts) // the user's Enter is not shown either

	type result struct {
		password []byte
		err      error
	}
	done := make(chan result, 1)
	go func() {
		password, err := term.ReadPassword(fd)
		done <- result{password, err}
	}()

	select {
	case r := <-done:
		return string(r.password), r.err
	case <-ctx.Done():
		return "", errors.Join(ctx.Err(), term.Restore(fd, visible))
	}
}
