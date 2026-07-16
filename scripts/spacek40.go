package scripts

import (
	"fmt"
	"os/exec"
	"strings"
)

func spacek40(args ...string) string {
	fmt.Print("spacek40 ")
	fmt.Println(strings.Join(args, " "))
	cmd := exec.Command("./spacek40", args...)
	output, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	return string(output)
}
