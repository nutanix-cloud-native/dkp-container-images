package patch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"strings"

	"github.com/d2iq-labs/copacetic-action/pkg/image"
)

type Report []Item

type Item struct {
	Image   string `json:"image"`
	Patched string `json:"patched,omitempty"`
	Error   string `json:"error"`
	Output  string `json:"output,omitempty"`
}

func WriteJSON(tasks []*Task, w io.Writer) error {
	r := Report{}

	for _, task := range tasks {
		if task == nil {
			continue
		}
		item := Item{
			Image: task.Image,
		}
		if task.Patch != nil {
			item.Patched = task.Patch.Patched
		}
		if task.Error != nil {
			item.Error = task.Error.Error()
			cmdErr := &image.CmdErr{}
			if errors.As(task.Error, &cmdErr) {
				item.Output = string(cmdErr.Output)
			}
		}

		r = append(r, item)
	}

	return json.NewEncoder(w).Encode(r)
}

func WriteMarkdown(ctx context.Context, report Report, w io.Writer, printCVEs bool) error {
	headers := []string{"Image", "Patched", "Error"}
	rows := make([][]string, 0, len(report))
	errorDetails := [][]string{}

	for i, row := range report {
		imageCell := formatImageCell(ctx, row.Image, printCVEs)
		patchedCell := formatImageCell(ctx, row.Patched, printCVEs)

		errorCell := ""
		if row.Error != "" {
			errorCell = fmt.Sprintf(`<a href="#error-%d">View error</a>`, i)
			detailsRow := []string{
				row.Image,
				fmt.Sprintf("error-%d", i),
				row.Error,
			}
			if len(row.Output) > 0 {
				detailsRow = append(detailsRow, row.Output)
			}
			errorDetails = append(errorDetails, detailsRow)
		}

		rows = append(rows, []string{imageCell, patchedCell, errorCell})
	}

	var b strings.Builder
	b.WriteString("## Patched images\n\n")
	b.WriteString(renderHtmlTable(headers, rows))
	b.WriteString("\n")

	if len(errorDetails) > 0 {
		b.WriteString("\n## Errors\n")
		for _, detail := range errorDetails {
			fmt.Fprintf(&b, "\n<a name=%q></a>\n", detail[1])
			detailsContent := make([]string, 0, len(detail)-2)
			for i := 2; i < len(detail); i++ {
				detailsContent = append(detailsContent, fmt.Sprintf("<pre>%s</pre>", html.EscapeString(detail[i])))
			}
			fmt.Fprintf(&b, "<details><summary>%s</summary>\n\n%s\n</details>\n", html.EscapeString(detail[0]), strings.Join(detailsContent, "\n"))
		}
	}

	_, err := io.WriteString(w, b.String())
	return err
}

func formatImageCell(ctx context.Context, imageRef string, printCVEs bool) string {
	if imageRef == "" {
		return ""
	}
	code := fmt.Sprintf("<code>%s</code>", html.EscapeString(imageRef))
	if !printCVEs {
		return code
	}
	return fmt.Sprintf("%s<br>%s", code, scanImage(ctx, imageRef))
}

func renderHtmlTable(headers []string, rows [][]string) string {
	headerCells := make([]string, 0, len(headers))
	for _, cell := range headers {
		headerCells = append(headerCells, fmt.Sprintf("<th>%s</th>", cell))
	}
	bodyRows := make([]string, 0, len(rows))
	for _, row := range rows {
		var rowHtml strings.Builder
		rowHtml.WriteString("<tr>")
		for _, cell := range row {
			fmt.Fprintf(&rowHtml, "<td>%s</td>", cell)
		}
		rowHtml.WriteString("</tr>")
		bodyRows = append(bodyRows, rowHtml.String())
	}
	return fmt.Sprintf("<table><thead><tr>%s</tr></thead><tbody>%s</tbody></table>", strings.Join(headerCells, ""), strings.Join(bodyRows, ""))
}

func scanImage(ctx context.Context, imageRef string) string {
	report, err := image.Scan(ctx, imageRef, image.ScanAllOS)
	if err != nil {
		return fmt.Sprintf("<code>%s</code>", html.EscapeString(err.Error()))
	}

	counts := map[string]int{
		"CRITICAL": 0,
		"HIGH":     0,
	}
	for _, vuln := range report.Vulnerabilities() {
		if _, ok := counts[vuln.Severity]; ok {
			counts[vuln.Severity]++
		}
	}

	severities := []string{"CRITICAL", "HIGH"}
	parts := make([]string, 0, len(severities))
	for _, severity := range severities {
		parts = append(parts, fmt.Sprintf("<code>%d</code> <b>%s</b>", counts[severity], severity))
	}
	return strings.Join(parts, " ")
}
