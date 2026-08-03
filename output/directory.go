package output

import "asks-gen/spacek40"

func MoveOutputFilesCmds(sk40 *spacek40.Spacek40, destPath string) []string {
	cmds := []string{}
	for _, outPath := range sk40.OutputFiles() {
		cmds = append(cmds, moveFileCommand(outPath, destPath))
	}

	return cmds
}

func moveFileCommand(src, dest string) string {
	return "if [ -e \"" + src + "\" ]; then mv \"" + src + "\" \"" + dest + "\"; fi"
}
