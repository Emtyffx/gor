package bencode

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

type Lexer struct {
	r *bufio.Reader
}

func NewLexer(r io.Reader) *Lexer {
	return &Lexer{
		r: bufio.NewReader(r),
	}
}

type wrongByteError struct {
	expected, got byte
}

func (e *wrongByteError) Error() string {
	return fmt.Sprintf("Expected byte %b, got %b", e.expected, e.got)

}

func (l *Lexer) consume(b byte) error {
	r, err := l.r.ReadByte()

	if err != nil {
		return err
	}

	if r != b {
		return &wrongByteError{expected: b, got: r}
	}

	return nil

}

func (l *Lexer) parseString() (string, error) {
	length := 0

	for {
		r, err := l.r.Peek(1)

		if err != nil {
			return "", err
		}

		b := r[0]

		if b >= '0' && b <= '9' {
			err := l.consume(b)

			if err != nil {
				return "", err
			}
			digit := b - '0'

			length = 10*length + int(digit)
		} else {
			break
		}

	}

	err := l.consume(':')

	if err != nil {
		return "", err
	}

	str := make([]byte, length)

	_, err = io.ReadFull(l.r, str)

	if err != nil {
		return "", err
	}

	return string(str), nil

}

func (l *Lexer) parseDictionary() (any, error) {
	err := l.consume('d')

	if err != nil {
		return nil, err
	}
	res := make(map[string]any)

	for {
		r, err := l.r.Peek(1)

		if err != nil {
			return nil, err
		}

		if r[0] == 'e' {

			l.consume('e')
			break
		}

		str, err := l.parseString()

		if err != nil {
			return nil, err
		}

		val, err := l.parseExpression()

		if err != nil {
			return nil, err
		}

		res[str] = val

	}
	return res, nil
}

func (l *Lexer) parseSlice() ([]any, error) {
	err := l.consume('l')
	res := make([]any, 0)

	if err != nil {
		return nil, err
	}

	for {
		r, err := l.r.Peek(1)

		if err != nil {
			return nil, err
		}

		if r[0] == 'e' {
			l.consume('e')
			break
		}

		val, err := l.parseExpression()

		if err != nil {
			return nil, err
		}

		res = append(res, val)
	}

	return res, nil

}

type EmptyIntError struct{}

func (e *EmptyIntError) Error() string {
	return "Error: Empty int in bencode is not allowed"
}

type InvalidIntError struct{}

func (e *InvalidIntError) Error() string {
	return "Error: Incorrect int passed inside bencode"
}

func (l *Lexer) parseInt() (int, error) {
	err := l.consume('i')

	if err != nil {
		return 0, err
	}

	strInt := ""

	for {

		r, err := l.r.Peek(1)

		if err != nil {
			return 0, err
		}

		l.consume(r[0])
		if r[0] == 'e' {
			break
		}

		if (r[0] >= '0' && r[0] <= '9') || r[0] == '-' {
			strInt = strInt + string(r[0])
		} else {
			return 0, &InvalidIntError{}
		}

	}

	if strInt == "" {
		return 0, &EmptyIntError{}
	}

	res, err := strconv.Atoi(strInt)

	if err != nil {
		return 0, err
	}

	return res, nil

}

func (l *Lexer) parseExpression() (any, error) {

	r, err := l.r.Peek(1)

	if err != nil {
		return nil, err
	}
	var res any

	switch r[0] {
	case 'd':
		res, err = l.parseDictionary()
	case 'i':
		res, err = l.parseInt()
	case 'l':
		res, err = l.parseSlice()
	default:
		res, err = l.parseString()

	}

	if err != nil {
		return nil, err
	}

	return res, nil
}

func (l *Lexer) Parse() (any, error) {
	return l.parseExpression()
}
