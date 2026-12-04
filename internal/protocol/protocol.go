package protocol

import "strings"

func Parse(line string) (string, string) {
	parts := strings.SplitN(line, " ", 2)
	cmd := strings.ToUpper(parts[0])
	arg := ""
	if len(parts) == 2{
		arg = parts[1]
	}
	return cmd, arg
}

func validName(name string) bool{
	return len(name) >= 1 && !strings.Contains(name, " ")
}