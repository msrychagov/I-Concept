package httptransport

import (
	"bytes"
	"net/http"
	"net/url"
	"strings"
	"vucdiagnostic/internal/platform/xlsx"
	"vucdiagnostic/internal/usecase"
)

// The exports of the teacher: tables with the numbers of the students in Excel.
func (h *Handler) exportTestXLSX(w http.ResponseWriter, r *http.Request) {
	group := r.URL.Query().Get("group")
	all := r.URL.Query().Get("all") == "1"
	table, err := h.service.ExportTestTable(h.teacherID(r), group, all)
	if err != nil {
		h.respond(w, nil, err)
		return
	}
	name := "Тест — последнее"
	if all {
		name = "Тест — все тестирования"
	}
	h.writeXLSX(w, exportName(name, group), table)
}

func (h *Handler) exportPotentialXLSX(w http.ResponseWriter, r *http.Request) {
	group := r.URL.Query().Get("group")
	table, err := h.service.ExportPotentialTable(h.teacherID(r), group)
	if err != nil {
		h.respond(w, nil, err)
		return
	}
	h.writeXLSX(w, exportName("Потенциал", group), table)
}

func exportName(name, group string) string {
	if group != "" {
		name += " — взвод " + strings.Map(func(r rune) rune {
			if strings.ContainsRune(`/\:*?"<>|`, r) || r < 0x20 {
				return '_'
			}
			return r
		}, group)
	}
	return name + ".xlsx"
}

func (h *Handler) writeXLSX(w http.ResponseWriter, filename string, tables ...usecase.ExportTable) {
	sheets := []xlsx.Sheet{}
	for _, table := range tables {
		sheets = append(sheets, xlsx.Sheet{Name: table.Title, Header: table.Header, Rows: table.Rows})
	}
	var output bytes.Buffer
	if err := xlsx.Write(&output, sheets); err != nil {
		h.respond(w, nil, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="vuc-export.xlsx"; filename*=UTF-8''`+url.PathEscape(filename))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(output.Bytes())
}
