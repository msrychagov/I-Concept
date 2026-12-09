package usecase

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"
	"vucdiagnostic/internal/domain/model"
)

// ExportTable is one sheet of an export: a row per student (or per testing of a
// student). A cell is a string, a float64 or nil for an empty cell. The numbers
// are those of the screens of the teacher; nothing new is counted here.
type ExportTable struct {
	Title  string
	Header []string
	Rows   [][]any
}

// exportColumns collects the columns of sessions of different bank versions or
// templates into one header. A new column goes right after the column that
// came before it in the same session, so a short template seen first does not
// break the order of the bank.
type exportColumns struct {
	keys  []string
	names map[string]string
	last  string
}

// next starts the columns of the next session.
func (c *exportColumns) next() { c.last = "" }

func (c *exportColumns) add(key, name string) {
	if c.names == nil {
		c.names = map[string]string{}
	}
	if _, seen := c.names[key]; !seen {
		at := 0
		if c.last != "" {
			at = slices.Index(c.keys, c.last) + 1
		}
		c.keys = slices.Insert(c.keys, at, key)
		c.names[key] = name
	}
	c.last = key
}

func roundTwo(value float64) float64 { return math.Round(value*100) / 100 }

// exportDate is the date of a stored RFC 3339 time in Moscow, as on the screens.
func exportDate(value string) string {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		if len(value) >= 10 {
			return value[:10]
		}
		return value
	}
	if moscow, err := time.LoadLocation("Europe/Moscow"); err == nil {
		t = t.In(moscow)
	} else {
		t = t.In(time.FixedZone("MSK", 3*3600))
	}
	return t.Format("02.01.2006")
}

// ExportTestTable lists the readings of the completed testings of the teacher's
// students: the latest testing of every student, or, with all, every testing.
// An empty group means all platoons.
func (a *Service) ExportTestTable(teacherID, group string, all bool) (ExportTable, error) {
	db, err := a.repo.ReadSnapshot()
	if err != nil {
		return ExportTable{}, err
	}
	names := map[string]string{}
	for _, account := range db.Students {
		names[account.ID] = account.Name
	}
	titles := map[string]string{}
	for _, assignment := range db.Assignments {
		titles[assignment.ID] = assignment.Title
	}
	person := func(s model.Session) string {
		if s.StudentID != "" {
			return "id:" + s.StudentID
		}
		return "name:" + s.Group + "\x00" + s.Participant
	}
	sessions := []model.Session{}
	latest := map[string]int{}
	for _, record := range db.Sessions {
		s := record.Session
		if s.Revoked || !s.Completed || s.Kind != "student" || !teacherOwnsSession(db, teacherID, s) || group != "" && s.Group != group {
			continue
		}
		if all {
			sessions = append(sessions, s)
			continue
		}
		key := person(s)
		if n, seen := latest[key]; seen {
			old := sessions[n]
			if measurementDate(s) > measurementDate(old) || measurementDate(s) == measurementDate(old) && s.ID > old.ID {
				sessions[n] = s
			}
			continue
		}
		latest[key] = len(sessions)
		sessions = append(sessions, s)
	}
	name := func(s model.Session) string { return cmp.Or(names[s.StudentID], s.Participant) }
	slices.SortFunc(sessions, func(x, y model.Session) int {
		return cmp.Or(strings.Compare(x.Group, y.Group), strings.Compare(name(x), name(y)),
			strings.Compare(measurementDate(x), measurementDate(y)), strings.Compare(x.ID, y.ID))
	})

	columns := exportColumns{}
	rows := []map[string]any{}
	for _, s := range sessions {
		row := map[string]any{}
		columns.next()
		slice := a.testSlice(s)
		portrait := a.TestPortrait(s)
		levels := map[string]string{}
		if portrait != nil {
			for _, m := range portrait.Methods {
				levels[m.ID] = m.LevelText
			}
		}
		for _, metric := range slice.Metrics {
			key := "n:" + metric.ID
			columns.add(key, metric.Section+" · "+metric.Name+" ("+metric.Unit+")")
			if metric.Value != nil {
				row[key] = roundTwo(*metric.Value)
			}
			if id, isMethod := strings.CutPrefix(metric.ID, "method:"); isMethod {
				columns.add("l:"+id, metric.Section+" · "+metric.Name+" (уровень)")
				if levels[id] != "" {
					row["l:"+id] = levels[id]
				}
			}
		}
		if portrait != nil {
			// The scales without a score (the activity questionnaire) have a level only.
			for _, m := range portrait.Methods {
				if m.Max <= m.Min {
					columns.add("l:"+m.ID, "Методики · "+m.Method+" · "+m.Name+" (уровень)")
					if m.LevelText != "" {
						row["l:"+m.ID] = m.LevelText
					}
				}
			}
			for _, code := range []string{"CS", "EV", "DP"} {
				if level := portrait.ComponentLevels[code]; level != "" {
					columns.add("c:"+code, "Компонент · "+componentNames[code]+" (уровень)")
					row["c:"+code] = level
				}
			}
			for _, kind := range portrait.Kinds {
				columns.add("k:"+kind.ID, "Вид деятельности · "+kind.Name+" (уровень)")
				if kind.LevelText != "" {
					row["k:"+kind.ID] = kind.LevelText
				}
			}
		}
		rows = append(rows, row)
	}

	header := []string{"ФИО", "Взвод", "Дата тестирования", "Тестирование"}
	for _, key := range columns.keys {
		header = append(header, columns.names[key])
	}
	table := ExportTable{Title: "Тест — последнее", Header: header, Rows: [][]any{}}
	if all {
		table.Title = "Тест — все тестирования"
	}
	for n, s := range sessions {
		line := []any{name(s), s.Group, exportDate(measurementDate(s)), cmp.Or(titles[s.AssignmentID], s.Wave)}
		for _, key := range columns.keys {
			line = append(line, rows[n][key])
		}
		table.Rows = append(table.Rows, line)
	}
	return table, nil
}

// ExportPotentialTable lists the levels of potential by the latest submitted
// autobiography of every student of the teacher, as «Потенциал по взводу».
func (a *Service) ExportPotentialTable(teacherID, group string) (ExportTable, error) {
	form, ok := a.forms[autobiographyForm]
	if !ok {
		return ExportTable{}, missingForm()
	}
	db, err := a.repo.ReadSnapshot()
	if err != nil {
		return ExportTable{}, err
	}
	owned := map[string]bool{}
	for _, as := range db.Assignments {
		if as.FormID == autobiographyForm && inTeacherScope(as.OwnerID, teacherID) {
			owned[as.ID] = true
		}
	}
	latest := map[string]model.FormSubmission{}
	for _, submission := range db.Submissions {
		if submission.FormID != autobiographyForm || !submission.Completed || !owned[submission.AssignmentID] {
			continue
		}
		if previous, seen := latest[submission.StudentID]; !seen || submission.CompletedAt > previous.CompletedAt {
			latest[submission.StudentID] = submission
		}
	}
	header := []string{"ФИО", "Взвод", "Дата сдачи"}
	for _, area := range potentialAreas {
		header = append(header, area.Title)
	}
	header = append(header, "Направления с высоким уровнем", "Государственные награды")
	table := ExportTable{Title: "Потенциал", Header: header, Rows: [][]any{}}
	students := slices.Clone(db.Students)
	slices.SortStableFunc(students, func(x, y model.Account) int {
		return cmp.Or(strings.Compare(x.Platoon, y.Platoon), strings.Compare(x.Name, y.Name))
	})
	for _, account := range students {
		submission, done := latest[account.ID]
		if !done || account.Role != "student" || !inTeacherScope(account.OwnerID, teacherID) || group != "" && account.Platoon != group {
			continue
		}
		potential := autobiographyPotential(form, submission.Answers)
		line := []any{account.Name, account.Platoon, exportDate(submission.CompletedAt)}
		for _, area := range potential.Areas {
			line = append(line, area.LevelText)
		}
		awards := []string{}
		for _, award := range potential.Awards {
			awards = append(awards, strings.TrimSpace(award.Name+" "+award.Year))
		}
		line = append(line, strings.Join(potential.High, ", "), strings.Join(awards, "; "))
		table.Rows = append(table.Rows, line)
	}
	return table, nil
}
