package output

import (
	"os"
	"selex-cli/spacek40"
)

func MoveOutputFilesCmds(sk40 *spacek40.Spacek40, destPath string) []string {
	cmds := []string{}
	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		cmds = append(cmds, "mkdir -p "+destPath)
	}
	for _, outPath := range sk40.OutputFiles() {
		cmds = append(cmds, moveFileCommand(outPath, destPath))
	}

	return cmds
}

func moveFileCommand(src, dest string) string {
	return "if [ -e \"" + src + "\" ]; then mv \"" + src + "\" \"" + dest + "\"; fi"
}
