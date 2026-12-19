package logger

import "fmt"

func Icon() {
	for _, i := range []string{
		"┬ ┬┌─┐┬ ┬┬  ┌─┐┌┐┌┌─┐", "└┬┘│  ├─┤│  ├─┤││││ ┬",
		" ┴ └─┘┴ ┴┴─┘┴ ┴┘└┘└─┘"} {

		fmt.Println(i)
	}
}
