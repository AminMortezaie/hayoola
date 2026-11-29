package knowledge

import "strings"

func ChunkMarkdown(content string, max int) []string {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil
	}
	if max < 1 {
		max = 1200
	}
	paras := strings.Split(content, "\n\n")
	out := make([]string, 0)
	var current strings.Builder
	flush := func() {
		if strings.TrimSpace(current.String()) != "" {
			out = append(out, strings.TrimSpace(current.String()))
			current.Reset()
		}
	}
	for _, p := range paras {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if len(p) > max {
			flush()
			for len(p) > max {
				end := max + 1
				if len(p) < end {
					end = len(p)
				}
				window := p[:end]
				cut := strings.LastIndex(window, " ")
				if cut < max/2 {
					cut = max
				}
				out = append(out, strings.TrimSpace(p[:cut]))
				p = strings.TrimSpace(p[cut:])
			}
			if p != "" {
				current.WriteString(p)
			}
			continue
		}
		if current.Len() > 0 && current.Len()+2+len(p) > max {
			flush()
		}
		if current.Len() > 0 {
			current.WriteString("\n\n")
		}
		current.WriteString(p)
	}
	flush()
	return out
}
