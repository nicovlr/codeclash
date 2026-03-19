package agent

import (
	"regexp"
	"strings"
)

type CodeBlock struct {
	Filename string
	Content  string
}

var codeBlockRe = regexp.MustCompile("(?s)```(?:\\w+)?\\s*\\n(.*?)```")
var filenameRe = regexp.MustCompile(`(?i)(?:file(?:name)?|path)\s*[:=]\s*` + "`?" + `([^\s` + "`" + `]+)` + "`?")

func ParseCodeBlocks(response string) []CodeBlock {
	var blocks []CodeBlock
	matches := codeBlockRe.FindAllStringSubmatchIndex(response, -1)

	for _, loc := range matches {
		content := strings.TrimSpace(response[loc[2]:loc[3]])
		if content == "" {
			continue
		}

		// Look for filename hint in the 3 lines before the code block
		searchStart := loc[0] - 200
		if searchStart < 0 {
			searchStart = 0
		}
		preamble := response[searchStart:loc[0]]

		filename := ""
		// Check for "filename: xxx" pattern
		if m := filenameRe.FindStringSubmatch(preamble); len(m) > 1 {
			filename = m[1]
		}
		// Check for **`filename`** or `filename` on the last line before the block
		if filename == "" {
			lines := strings.Split(strings.TrimSpace(preamble), "\n")
			if len(lines) > 0 {
				lastLine := lines[len(lines)-1]
				// Match backtick-wrapped filenames
				re := regexp.MustCompile("`([^`]+\\.[a-zA-Z]+)`")
				if m := re.FindStringSubmatch(lastLine); len(m) > 1 {
					filename = m[1]
				}
			}
		}

		blocks = append(blocks, CodeBlock{
			Filename: filename,
			Content:  content,
		})
	}

	return blocks
}
