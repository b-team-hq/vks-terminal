package main

import (
	"bufio"
	"errors"
	"io"
	"strings"
)

// token reads the portal session token, one line, from r and keeps it in the state directory. The
// token is never printed or passed as an argument.
func (e *env) token(r io.Reader) error {
	line, err := bufio.NewReader(io.LimitReader(r, 64<<10)).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	token := strings.TrimSpace(line)
	if token == "" {
		return errors.New("no token on standard input")
	}
	for i := 0; i < len(token); i++ {
		if token[i] <= ' ' || token[i] > '~' {
			return errors.New("the token on standard input has characters a token cannot have")
		}
	}
	return e.state.saveToken(token)
}
