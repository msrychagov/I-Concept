package usecase

import (
	"cmp"
	"fmt"
	"strings"
	"time"
	"vucdiagnostic/internal/domain/model"
)

// The questionnaire of the center (the paper form «Анкета заполняется
// печатными буквами», decided 8 December 2026): the program fills it from the
// submitted autobiography and the account, as the printed autobiography. What
// the autobiography does not ask (СНИЛС, ИНН, the post in the platoon, the
// group, the citizenship, the category of fitness, the temporary
// registration) stays an empty line for the student to write by hand; the
// questionnaire of the autobiography is not changed and these are not stored.

// QuestionnaireField is one line of the form; an empty Value is a blank line.
// Choices are printed under the line for the student to underline.
type QuestionnaireField struct {
	Label   string `json:"label"`
	Value   string `json:"value"`
	Note    string `json:"note,omitempty"`
	Choices string `json:"choices,omitempty"`
}

// QuestionnaireItem is a numbered item or a lettered part of item 7.
type QuestionnaireItem struct {
	Number string               `json:"number"`
	Title  string               `json:"title,omitempty"`
	Fields []QuestionnaireField `json:"fields"`
}

type PaperQuestionnaire struct {
	Student string              `json:"student"`
	Items   []QuestionnaireItem `json:"items"`
	// Date is the Moscow day the autobiography was submitted, «15.09.2024».
	Date    string `json:"date"`
	Surname string `json:"surname"`
}

// formDate is «14.05.2001» for 2001-05-14.
func formDate(value string) string {
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return value
	}
	return date.Format("02.01.2006")
}

// languageDegrees are the numbers of the form: «читаю и перевожу со словарём
// (1), читаю и могу объясняться (2), владею свободно (3)».
var languageDegrees = map[string]string{"dict": "1", "talk": "2", "fluent": "3"}

// livingAddress is where the student lives: the address of permanent
// registration or the one he lives at.
func livingAddress(r textReader) string {
	address := r.typed("reg_address")
	if region := r.option("reg_region"); !containsFold(address, region) {
		address = joinNonEmpty(", ", region, address)
	}
	if r.is("lives_at_reg", "no") {
		return r.typed("live_address")
	}
	return address
}

// relativeFields are name, birth date and address of a relative of item 7.
func relativeFields(relative textReader, home string) []QuestionnaireField {
	if !relative.is("known", "yes") {
		return []QuestionnaireField{{Label: "Фамилия, имя, отчество", Value: "сведений не имею"}}
	}
	address := relative.typed("address")
	if relative.is("with_me", "yes") {
		address = home
	}
	if !relative.is("alive", "yes") {
		address = cmp.Or(kindOf(relative).died, "умер(ла)") + " в " + relative.code("death_year") + " году"
	}
	return []QuestionnaireField{
		{Label: "Фамилия, имя, отчество", Value: relative.typed("name")},
		{Label: "Дата рождения", Value: formDate(relative.code("birth"))},
		{Label: "Адрес проживания", Note: "полностью, с указанием индекса", Value: address},
	}
}

func paperQuestionnaire(form model.Form, account model.Account, submission model.FormSubmission) PaperQuestionnaire {
	answers := formAnswers(submission.Answers)
	about := sectionReader(form, "about", answers)
	hse := sectionReader(form, "hse", answers)
	family := sectionReader(form, "family", answers)
	relatives := sectionReader(form, "relatives", answers)
	military := sectionReader(form, "military", answers)
	languages := sectionReader(form, "languages", answers)
	home := livingAddress(sectionReader(form, "address", answers))
	name := strings.Join(strings.Fields(account.Name), " ")

	faculty := "hse_faculty_" + hse.code("hse_campus")
	facultyText := ""
	if !hse.is(faculty, "other") {
		facultyText = hse.option(faculty)
	}
	// A master's student has a bachelor's diploma, a bachelor's student has
	// none yet; a specialist's is left for the student.
	diploma := map[string]string{"magistratura": "есть", "bakalavriat": "нет"}[hse.code("hse_level")]
	graduation := ""
	if _, year, ok := monthOf(hse.code("hse_end")); ok {
		graduation = fmt.Sprint(year)
	}

	place := about.typed("birth_place")
	where := about.option("birth_country")
	if about.is("birth_country", "RU") {
		where = about.option("birth_region")
	}
	if containsFold(place, where) {
		where = ""
	}
	nationality := maleNationality[about.code("nationality")]
	if about.is("nationality", "other") {
		nationality = about.typed("nationality_other")
	}
	registration := sectionReader(form, "address", answers)
	permanent := registration.typed("reg_address")
	if region := registration.option("reg_region"); !containsFold(permanent, region) {
		permanent = joinNonEmpty(", ", region, permanent)
	}

	items := []QuestionnaireItem{
		{Number: "1", Fields: []QuestionnaireField{{Label: "Фамилия, Имя, Отчество", Value: name}}},
		{Number: "2", Fields: []QuestionnaireField{{Label: "Должность по учебному взводу"}, {Label: "№ взвода", Value: account.Platoon}}},
		{Number: "3", Fields: []QuestionnaireField{{Label: "Факультет", Value: facultyText}}},
		{Number: "4", Fields: []QuestionnaireField{
			{Label: "Направление подготовки", Value: hse.typed("hse_program")},
			{Label: "№ группы"},
			{Label: "Диплом бакалавра", Value: diploma, Choices: "есть / нет"},
			{Label: "Год окончания вуза", Value: graduation},
		}},
		{Number: "5", Fields: []QuestionnaireField{
			{Label: "Дата рождения", Value: formDate(about.code("birth_date"))},
			{Label: "Место рождения", Value: joinNonEmpty(", ", place, where)},
			{Label: "Домашний адрес по месту постоянной регистрации", Note: "с индексом", Value: permanent},
		}},
		{Number: "6", Fields: []QuestionnaireField{
			{Label: "Гражданство"},
			{Label: "Национальность", Value: nationality},
			{Label: "СНИЛС"},
			{Label: "ИНН"},
		}},
	}

	// Item 7: father, mother, then every other close relative as «в)».
	var father, mother []textReader
	others := []textReader{}
	for _, relative := range sortedRelatives(relatives) {
		switch relative.code("kind") {
		case "father":
			father = append(father, relative)
		case "mother":
			mother = append(mother, relative)
		default:
			others = append(others, relative)
		}
	}
	parent := func(letter, title string, list []textReader) QuestionnaireItem {
		item := QuestionnaireItem{Number: letter, Title: title}
		if len(list) == 0 {
			item.Fields = []QuestionnaireField{{Label: "Фамилия, имя, отчество"}, {Label: "Дата рождения"}, {Label: "Адрес проживания", Note: "полностью, с указанием индекса"}}
			return item
		}
		item.Fields = relativeFields(list[0], home)
		return item
	}
	items = append(items, QuestionnaireItem{Number: "7", Title: "Сведения о родственниках", Fields: []QuestionnaireField{}},
		parent("а", "Отец", father), parent("б", "Мать", mother))
	if len(others) == 0 {
		items = append(items, QuestionnaireItem{Number: "в", Title: "Близкий родственник", Fields: []QuestionnaireField{{Label: "Степень родства"}, {Label: "Фамилия, имя, отчество"}, {Label: "Дата рождения"}, {Label: "Адрес проживания", Note: "полностью, с указанием индекса"}}})
	}
	for _, relative := range others {
		degree := kindOf(relative).title
		if relative.is("kind", "other") {
			degree = "близкий родственник"
		}
		fields := append([]QuestionnaireField{{Label: "Степень родства", Value: midSentence(degree)}}, relativeFields(relative, home)...)
		items = append(items, QuestionnaireItem{Number: "в", Title: "Близкий родственник", Fields: fields})
	}

	spouse := QuestionnaireItem{Number: "г", Title: "Семейное положение", Fields: []QuestionnaireField{{Label: "Ваше семейное положение", Value: maritalStatus[family.code("marital")]}}}
	if family.is("marital", "married") {
		address := family.typed("spouse_address")
		if family.is("spouse_with_me", "yes") {
			address = home
		}
		spouse.Fields = append(spouse.Fields,
			QuestionnaireField{Label: "Фамилия, имя, отчество супруги", Value: joinNonEmpty(" ", family.typed("spouse_last"), family.typed("spouse_first"), family.typed("spouse_middle"))},
			QuestionnaireField{Label: "Девичья фамилия жены", Value: family.typed("spouse_maiden")},
			QuestionnaireField{Label: "Дата рождения", Value: formDate(family.code("spouse_birth"))},
			QuestionnaireField{Label: "Адрес проживания супруги", Note: "полностью, с указанием индекса", Value: address})
	}
	children := "нет"
	if family.is("children_has", "yes") {
		list := []string{}
		for _, child := range family.records("children_list") {
			list = append(list, joinNonEmpty(", ", child.typed("child_name"), formDate(child.code("child_birth"))))
		}
		children = strings.Join(list, "; ")
	}
	items = append(items, spouse, QuestionnaireItem{Number: "д", Title: "Дети", Fields: []QuestionnaireField{{Label: "Фамилия, имя, отчество, дата рождения", Value: children}}})

	// Items 8 and 9: the autobiography asks where the student is registered
	// now and where he was before the university, not which registration it is
	// by; the commissariat before the university, when another, is added to
	// item 8 and item 9 is left for the student.
	current := commissariat(military.typed("vk_district"), military.option("vk_region"))
	current = strings.TrimPrefix(current, "военном комиссариате ")
	if military.is("vk_same", "no") {
		previous := strings.TrimPrefix(commissariat(military.typed("vk_prev_district"), military.option("vk_prev_region")), "военном комиссариате ")
		current += "; до поступления в университет — " + previous
	}
	items = append(items,
		QuestionnaireItem{Number: "8", Fields: []QuestionnaireField{{Label: "Военный комиссариат, в котором состоите (состояли) на воинском учёте по месту постоянной регистрации", Value: current}}},
		QuestionnaireItem{Number: "9", Fields: []QuestionnaireField{
			{Label: "Военный комиссариат, в котором состоите на воинском учёте по месту временной регистрации"},
			{Label: "Категория годности", Choices: "годен / годен с незн. огран. / огран. годен / временно не годен / не годен"},
		}})

	spoken := "не владею"
	if languages.is("lang_has", "yes") {
		list := []string{}
		for _, l := range languages.records("lang_list") {
			language := midSentence(l.option("language"))
			if l.is("language", "other") {
				language = l.typed("language_other")
			}
			if degree := languageDegrees[l.code("degree")]; degree != "" {
				language += " (" + degree + ")"
			}
			list = append(list, language)
		}
		spoken = strings.Join(list, ", ")
	}
	items = append(items, QuestionnaireItem{Number: "10", Fields: []QuestionnaireField{{Label: "Владение иностранными языками", Note: "степень владения: читаю и перевожу со словарём (1), читаю и могу объясняться (2), владею свободно (3)", Value: spoken}}})

	surname := ""
	if words := strings.Fields(name); len(words) > 0 {
		surname = words[0]
	}
	date := ""
	if at, err := time.Parse(time.RFC3339, cmp.Or(submission.CompletedAt, submission.Updated)); err == nil {
		date = at.In(moscow).Format("02.01.2006")
	}
	return PaperQuestionnaire{Student: name, Items: items, Date: date, Surname: surname}
}

// QuestionnaireFor returns the questionnaire of a submitted autobiography of
// the teacher's assignments.
func (a *Service) QuestionnaireFor(teacherID, id string) (PaperQuestionnaire, error) {
	db, err := a.repo.ReadSnapshot()
	if err != nil {
		return PaperQuestionnaire{}, err
	}
	for _, submission := range db.Submissions {
		if submission.ID == id && submission.FormID == autobiographyForm && submission.Completed && teacherOwnsSubmission(db, teacherID, submission) {
			return a.questionnaireOf(db, submission)
		}
	}
	return PaperQuestionnaire{}, missingAutobiography()
}

// OwnQuestionnaire returns the questionnaire of the student's own submitted autobiography.
func (a *Service) OwnQuestionnaire(loginToken, id string) (PaperQuestionnaire, error) {
	db, err := a.repo.ReadSnapshot()
	if err != nil {
		return PaperQuestionnaire{}, err
	}
	student, ok := accountIn(db, loginToken, "student")
	if !ok {
		return PaperQuestionnaire{}, problem(Unauthenticated, "Войдите в кабинет.")
	}
	for _, submission := range db.Submissions {
		if submission.ID == id && submission.StudentID == student.ID && submission.FormID == autobiographyForm && submission.Completed {
			return a.questionnaireOf(db, submission)
		}
	}
	return PaperQuestionnaire{}, missingAutobiography()
}

func (a *Service) questionnaireOf(db model.Database, submission model.FormSubmission) (PaperQuestionnaire, error) {
	form, known := a.forms[submission.FormID]
	if !known {
		return PaperQuestionnaire{}, missingAutobiography()
	}
	for _, account := range db.Students {
		if account.ID == submission.StudentID {
			return paperQuestionnaire(form, account, submission), nil
		}
	}
	return PaperQuestionnaire{}, missingAutobiography()
}
