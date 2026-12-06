package gateway

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strings"
)

const pageHTML = `
<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>ВышBuild</title>
  <style>
    body { font-family: sans-serif; max-width: 1000px; margin: 30px auto; padding: 15px; }
    table { border-collapse: collapse; width: 100%; }
    th, td { border: 1px solid #cbcbc0; padding: 10px; text-align: left; vertical-align: top; }
    .error { color: rgb(255, 0, 157); }
  </style>
</head>
<body>
  <h1>ВышBuild отчёты</h1>
  <p>Проверка структуры Go-проекта.</p>
  <form method="get" action="/">
    <label>
      ID задания:
      <input name="assignment_id" value="{{.AssignmentID}}" required>
    </label>
    <button>Показать</button>
  </form>
  {{if .Error}}
    <p class="error">{{.Error}}</p>
  {{end}}
  {{with .Result}}
    <h2>Задание {{.AssignmentID}}</h2>
    <p>
      Всего отчётов: {{.Summary.TotalReports}}.
      Успешных: {{.Summary.Successful}}.
      Неуспешных: {{.Summary.Unsuccessful}}.
    </p>
    {{if .Reports}}
      <table>
        <tr>
          <th>Студент</th>
          <th>Проверено</th>
          <th>Статус</th>
          <th>Результат и детали</th>
        </tr>
        {{range .Reports}}
          <tr>
            <td>{{.StudentID}}</td>
            <td>{{.CheckedAt.UTC.Format "02.01.2006 15:04:05"}}</td>
            <td>{{.Status}}</td>
            <td>
              <strong>
                {{if .Success}}Проверка пройдена{{else}}Проверка не пройдена{{end}}
              </strong>
              <ul>
                {{range .Checks}}
                  <li>
                    {{if .Passed}}{{else}}{{end}} {{.Message}}
                  </li>
                {{end}}
              </ul>
              <a href="/reports/{{.ID}}">JSON отчёта</a>
            </td>
          </tr>
        {{end}}
      </table>
    {{else}}
      <p>Отчётов пока нет.</p>
    {{end}}
  {{end}}
</body>
</html>
`

var pageTemplate = template.Must(template.New("reports").Parse(pageHTML))

type pageData struct {
	AssignmentID string
	Result       *AssignmentReports
	Error        string
}

func (h *handler) reportsPage(w http.ResponseWriter, r *http.Request) {
	data := pageData{AssignmentID: strings.TrimSpace(r.URL.Query().Get("assignment_id"))}
	status := http.StatusOK
	if data.AssignmentID != "" {
		result, err := h.service.GetAssignmentReports(r.Context(), data.AssignmentID)
		if err != nil {
			log.Printf("get reports for page: %v", err)
			status, data.Error = serviceError(err)
		} else {
			data.Result = &result
		}
	}
	var content bytes.Buffer
	if err := pageTemplate.Execute(&content, data); err != nil {
		log.Printf("render reports page: %v", err)
		http.Error(w, "Could not render page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(content.Bytes()); err != nil {
		log.Printf("write reports page: %v", err)
	}
}
