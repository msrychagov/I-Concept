package usecase

import (
	"maps"
	"strings"
	"testing"
	"vucdiagnostic/internal/domain/model"
)

// questionnaireLines flattens the questionnaire to «7в. Степень родства: брат».
func questionnaireLines(q PaperQuestionnaire) map[string]string {
	lines := map[string]string{}
	number := ""
	for _, item := range q.Items {
		if strings.ContainsAny(item.Number, "абвгд") {
			item.Number = "7" + item.Number
		}
		number = item.Number
		for _, f := range item.Fields {
			key := number + ". " + f.Label
			for n := 2; hasKey(lines, key); n++ {
				key = number + ". " + f.Label + " #" + string(rune('0'+n))
			}
			lines[key] = f.Value
		}
	}
	return lines
}

func hasKey(m map[string]string, key string) bool { _, ok := m[key]; return ok }

func TestQuestionnaireFilledFromTheAutobiography(t *testing.T) {
	form := autobiography(t)
	values := maps.Clone(sokolov)
	values["lang_has"] = "yes"
	values["lang_list"] = []record{{"language": "angliyskiy", "degree": "talk", "practice": []string{"school"}, "school_kind": "regular"}}
	values["vk_same"] = "no"
	values["vk_prev_region"] = "77"
	values["vk_prev_district"] = "Пресненского района"
	submission := model.FormSubmission{FormID: autobiographyForm, Completed: true, CompletedAt: "2024-09-14T22:30:00Z", Answers: answersOf(t, form, values)}
	q := paperQuestionnaire(form, model.Account{Name: " Соколов  Андрей Викторович ", Platoon: "2402"}, submission)
	got := questionnaireLines(q)
	want := map[string]string{
		"1. Фамилия, Имя, Отчество":                 "Соколов Андрей Викторович",
		"2. Должность по учебному взводу":           "",
		"2. № взвода":                               "2402",
		"3. Факультет":                              "Факультет менеджмента",
		"4. Направление подготовки":                 "Логистика и управление цепями поставок",
		"4. № группы":                               "",
		"4. Диплом бакалавра":                       "нет",
		"4. Год окончания вуза":                     "2028",
		"5. Дата рождения":                          "11.02.2003",
		"5. Место рождения":                         "г. Дзержинск, Нижегородская область",
		"6. Гражданство":                            "",
		"6. Национальность":                         "русский",
		"6. СНИЛС":                                  "",
		"6. ИНН":                                    "",
		"7а. Фамилия, имя, отчество":                "Соколов Виктор Петрович",
		"7а. Дата рождения":                         "20.01.1972",
		"7б. Фамилия, имя, отчество":                "Соколова Татьяна Ивановна",
		"7б. Адрес проживания":                      "Нижегородская обл., г. Дзержинск, ул. Гагарина, д. 5, кв. 12",
		"7в. Степень родства":                       "",
		"7г. Ваше семейное положение":               "женат",
		"7г. Фамилия, имя, отчество супруги":        "Соколова Ольга Игоревна",
		"7г. Девичья фамилия жены":                  "Белова",
		"7г. Адрес проживания супруги":              "г. Нижний Новгород, ул. Белинского, д. 10, кв. 4",
		"7д. Фамилия, имя, отчество, дата рождения": "Мария, 03.11.2025",
		"9. Категория годности":                     "",
		"10. Владение иностранными языками":         "английский (2)",
	}
	for key, value := range want {
		if have, ok := got[key]; !ok || have != value {
			t.Errorf("%s = %q (present %v), want %q", key, have, ok, value)
		}
	}
	if address := got["5. Домашний адрес по месту постоянной регистрации"]; !strings.Contains(address, "г. Дзержинск, ул. Гагарина, д. 5, кв. 12") {
		t.Errorf("permanent address: %q", address)
	}
	if vk := got["8. Военный комиссариат, в котором состоите (состояли) на воинском учёте по месту постоянной регистрации"]; !strings.Contains(vk, "города Дзержинска") || !strings.Contains(vk, "до поступления в университет — Пресненского района") {
		t.Errorf("commissariat: %q", vk)
	}
	for _, item := range q.Items {
		if item.Fields == nil {
			t.Errorf("item %s has null fields", item.Number)
		}
	}
	if q.Date != "15.09.2024" || q.Surname != "Соколов" {
		t.Errorf("date and surname: %q %q", q.Date, q.Surname)
	}
}

func TestQuestionnaireRelativesBeyondParents(t *testing.T) {
	form := autobiography(t)
	values := maps.Clone(sokolov)
	values["marital"] = "single"
	values["children_has"] = "no"
	values["rel_list"] = []record{
		{"kind": "father", "known": "no"},
		{"kind": "brother", "known": "yes", "name": "Соколов Илья Викторович", "birth": "2008-03-01", "alive": "yes", "work": "student", "with_me": "yes", "foreign": "no", "crim": "no"},
		{"kind": "grandfather", "known": "yes", "name": "Соколов Пётр Ильич", "birth": "1940-05-05", "alive": "no", "death_year": "2019"},
	}
	submission := model.FormSubmission{FormID: autobiographyForm, Completed: true, CompletedAt: "2024-09-14T10:00:00Z", Answers: answersOf(t, form, values)}
	got := questionnaireLines(paperQuestionnaire(form, model.Account{Name: "Соколов Андрей Викторович"}, submission))
	want := map[string]string{
		"7а. Фамилия, имя, отчество":                "сведений не имею",
		"7б. Фамилия, имя, отчество":                "",
		"7в. Степень родства":                       "брат",
		"7в. Адрес проживания":                      "г. Нижний Новгород, ул. Белинского, д. 10, кв. 4",
		"7в. Степень родства #2":                    "дедушка",
		"7в. Адрес проживания #2":                   "умер в 2019 году",
		"7г. Ваше семейное положение":               "холост",
		"7д. Фамилия, имя, отчество, дата рождения": "нет",
	}
	for key, value := range want {
		if have, ok := got[key]; !ok || have != value {
			t.Errorf("%s = %q (present %v), want %q", key, have, ok, value)
		}
	}
	if _, ok := got["7г. Девичья фамилия жены"]; ok {
		t.Error("spouse lines for a single student")
	}
}
