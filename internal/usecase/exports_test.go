package usecase

import (
	"encoding/json"
	"strings"
	"testing"
	"vucdiagnostic/internal/domain/model"
)

func TestExportTestTableTakesTheLatestTestingOfOwnStudents(t *testing.T) {
	a := testApp(t)
	older := dynamicsSession(a, "older", "2026-10-01T10:00:00Z")
	latest := dynamicsSession(a, "latest", "2026-11-20T21:30:00Z")
	latest.Answers = map[string]int{"I001": 5, "I002": 4, "I003": 4}
	other, otherOwner, draft := clone(latest), clone(latest), clone(latest)
	other.ID, other.StudentID, other.Participant, other.Group = "other", "two", "Второй", "102"
	otherOwner.ID, otherOwner.TeacherID = "other-owner", "someone-else"
	draft.ID, draft.Completed, draft.Updated = "draft", false, "2026-12-01T10:00:00Z"
	if err := a.repo.Update(func(db *model.Database) error {
		for _, s := range []model.Session{latest, older, other, otherOwner, draft} {
			db.Sessions = append(db.Sessions, model.SessionRecord{Session: s})
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	table, err := a.ExportTestTable("owner", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(table.Rows) != 2 || table.Rows[0][0] != "Студент" || table.Rows[1][0] != "Второй" {
		t.Fatalf("rows: %v", table.Rows)
	}
	// The date is that of Moscow: 21:30 UTC is already the next day.
	if table.Rows[0][1] != "101" || table.Rows[0][2] != "21.11.2026" {
		t.Fatalf("first row: %v", table.Rows[0][:4])
	}
	// The first indicator: 5, 4 and a reversed 4 — the latest testing, not the older one (3).
	if len(table.Header) != len(table.Rows[0]) || table.Rows[0][4] != any(3.67) {
		t.Fatalf("no mean of the latest testing: %v / %v", table.Header, table.Rows[0])
	}

	all, err := a.ExportTestTable("owner", "101", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Rows) != 2 || all.Rows[0][2] != "01.10.2026" || all.Rows[1][2] != "21.11.2026" {
		t.Fatalf("all testings of platoon 101: %v", all.Rows)
	}
	if none, _ := a.ExportTestTable("nobody", "", true); len(none.Rows) != 0 {
		t.Fatalf("testings of another teacher: %v", none.Rows)
	}
}

func TestExportPotentialTableTakesTheLatestAutobiography(t *testing.T) {
	s := testApp(t)
	first := signUp(t, s, "student", "first@example.test", "101").Account
	second := signUp(t, s, "student", "second@example.test", "102").Account
	assignment := addFormAssignment(t, s, "", first.OwnerID)
	answers := func(values answerSet) map[string]json.RawMessage {
		result := map[string]json.RawMessage{}
		for key, value := range values {
			result[key] = raw(t, value)
		}
		return result
	}
	strong := answers(answerSet{"sport_has": "yes", "sport_list": []record{{"sport_kind": "sambo", "sport_now": "now", "sport_years": "y5", "sport_rank": "kms", "sport_level": "russia"}}})
	if err := s.repo.Update(func(db *model.Database) error {
		add := func(student model.Account, completedAt string, values map[string]json.RawMessage) {
			db.Submissions = append(db.Submissions, model.FormSubmission{ID: uuid(), FormID: "autobiography", FormVersion: "1.0", StudentID: student.ID, AssignmentID: assignment, Completed: true, CompletedAt: completedAt, SavedSections: []string{}, Answers: values})
		}
		add(first, "2026-10-01T10:00:00Z", answers(answerSet{"sport_has": "no"}))
		add(first, "2026-10-10T10:00:00Z", strong)
		add(second, "2026-10-05T10:00:00Z", answers(answerSet{"sport_has": "no"}))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	table, err := s.ExportPotentialTable(first.OwnerID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(table.Header) != 11 || table.Header[3] != "Спорт" || len(table.Rows) != 2 {
		t.Fatalf("table: %v / %v", table.Header, table.Rows)
	}
	if row := table.Rows[0]; row[1] != "101" || row[2] != "10.10.2026" || row[3] != "высокий" || row[9] != "Спорт" {
		t.Fatalf("first student: %v", row)
	}
	if row := table.Rows[1]; row[1] != "102" || row[3] != "не выражен" || row[9] != "" {
		t.Fatalf("second student: %v", row)
	}
	if one, _ := s.ExportPotentialTable(first.OwnerID, "102"); len(one.Rows) != 1 {
		t.Fatalf("platoon 102: %v", one.Rows)
	}
}

func TestExportColumnsKeepTheOrderOfEverySession(t *testing.T) {
	c := exportColumns{}
	for _, session := range [][]string{{"a", "c"}, {"a", "b", "c", "d"}, {"x", "a"}} {
		c.next()
		for _, key := range session {
			c.add(key, key)
		}
	}
	if got := strings.Join(c.keys, ""); got != "xabcd" {
		t.Fatalf("columns: %s", got)
	}
}
