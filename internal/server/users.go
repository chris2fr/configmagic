package server

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
	"golang.org/x/term"
)

const usersUsage = `usage: configmagic-server users add|passwd FILE EMAIL    (the password is read from the terminal, or from standard input)
       configmagic-server users remove FILE EMAIL
       configmagic-server users list FILE
`

// UsersCommand manages the users file of the "password" sign-in. Passwords are never taken
// from the command line (they would stay in the shell history and in the process list).
func UsersCommand(args []string, in *os.File, stdout, stderr io.Writer) int {
	if len(args) < 2 {
		fmt.Fprint(stderr, usersUsage)
		return 2
	}
	u := &auth.Users{Path: args[1]}
	switch args[0] {
	case "list":
		l, err := u.List()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		for _, e := range l {
			fmt.Fprintln(stdout, e)
		}
		return 0
	case "remove":
		if len(args) != 3 {
			fmt.Fprint(stderr, usersUsage)
			return 2
		}
		if err := u.Remove(args[2]); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, "removed", strings.ToLower(args[2]))
		return 0
	case "add", "passwd":
		if len(args) != 3 {
			fmt.Fprint(stderr, usersUsage)
			return 2
		}
		l, _ := u.List()
		has := false
		for _, e := range l {
			has = has || e == strings.ToLower(args[2])
		}
		if args[0] == "add" && has {
			fmt.Fprintf(stderr, "%s is already in %s: use \"users passwd\" to change the password\n", args[2], args[1])
			return 1
		}
		if args[0] == "passwd" && !has {
			fmt.Fprintf(stderr, "%s is not in %s: use \"users add\"\n", args[2], args[1])
			return 1
		}
		pw, err := readNewPassword(in, stderr)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := u.Set(args[2], pw); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, "saved", strings.ToLower(args[2]))
		return 0
	}
	fmt.Fprint(stderr, usersUsage)
	return 2
}

func readNewPassword(in *os.File, stderr io.Writer) (string, error) {
	if term.IsTerminal(int(in.Fd())) {
		fmt.Fprint(stderr, "Password: ")
		a, err := term.ReadPassword(int(in.Fd()))
		fmt.Fprintln(stderr)
		if err != nil {
			return "", err
		}
		fmt.Fprint(stderr, "Again: ")
		b, err := term.ReadPassword(int(in.Fd()))
		fmt.Fprintln(stderr)
		if err != nil {
			return "", err
		}
		if string(a) != string(b) {
			return "", fmt.Errorf("the two passwords differ")
		}
		return string(a), nil
	}
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && line == "" {
		return "", fmt.Errorf("no password on standard input")
	}
	return strings.TrimRight(line, "\r\n"), nil
}
