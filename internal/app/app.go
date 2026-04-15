package app

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/emtyffx/gor/internal/bencode"
)

func Run() error {
	args := os.Args

	if len(args) > 1 {
		filePath := args[1]

		file, err := os.OpenFile(filePath, os.O_RDONLY, 0421)

		if err != nil {
			return err
		}

		l := bencode.NewLexer(file)

		res, err := l.Parse()

		if err != nil {
			return err
		}
		str, err := json.Marshal(res)

		if err != nil {
			return err
		}

		fmt.Println(string(str))
	}
	return nil

}
