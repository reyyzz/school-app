package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Student is one row of the dashboard (students JOIN majors).
type Student struct {
	ID    int
	NIM   string
	Name  string
	Major string
}

// StudentForm is the data typed into the create/edit form (and sent to the JSON API).
type StudentForm struct {
	NIM     string
	Name    string
	MajorID int
}

type IndexPage struct {
	User     Session
	Students []Student
}

type FormPage struct {
	User   Session
	ID     int
	Form   StudentForm
	Majors []Major
	Error  string
}

// validateStudent returns an error message, or "" when the data is fine.
// The web forms and the JSON API both use it, so they follow the same rules.
func validateStudent(f StudentForm) string {
	if f.NIM == "" || len(f.NIM) > 20 {
		return "NIM must be a valid number!"
	}
	for _, c := range f.NIM {
		if c < '0' || c > '9' {
			return "NIM must be a valid number!"
		}
	}
	if strings.TrimSpace(f.Name) == "" {
		return "Name is required."
	}
	if len([]rune(f.Name)) > 100 {
		return "Name is too long (max 100 characters)."
	}
	if f.MajorID <= 0 {
		return "Please choose a major."
	}
	return ""
}

func indexHandler(w http.ResponseWriter, r *http.Request, s Session) {
	rows, err := db.Query(`
		SELECT s.id, s.nim, s.name, m.name
		FROM students s
		JOIN majors m ON s.major_id = m.id
		ORDER BY s.id DESC`)
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	page := IndexPage{User: s}
	for rows.Next() {
		var st Student
		if err := rows.Scan(&st.ID, &st.NIM, &st.Name, &st.Major); err != nil {
			log.Println(err)
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}
		page.Students = append(page.Students, st)
	}
	tpl.ExecuteTemplate(w, "index.html", page)
}

func formFromRequest(r *http.Request) StudentForm {
	majorID, _ := strconv.Atoi(r.FormValue("major_id"))
	return StudentForm{
		NIM:     strings.TrimSpace(r.FormValue("nim")),
		Name:    strings.TrimSpace(r.FormValue("name")),
		MajorID: majorID,
	}
}

func createHandler(w http.ResponseWriter, r *http.Request, s Session) {
	majors, err := listMajors()
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	page := FormPage{User: s, Majors: majors}

	if r.Method == http.MethodPost {
		page.Form = formFromRequest(r)
		if msg := validateStudent(page.Form); msg != "" {
			page.Error = msg
		} else if _, err := db.Exec("INSERT INTO students (nim, name, major_id) VALUES (?, ?, ?)",
			page.Form.NIM, page.Form.Name, page.Form.MajorID); err != nil {
			page.Error = saveError(err)
		} else {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
	}
	tpl.ExecuteTemplate(w, "create.html", page)
}

func editHandler(w http.ResponseWriter, r *http.Request, s Session) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Student not found.", http.StatusNotFound)
		return
	}
	majors, err := listMajors()
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	page := FormPage{User: s, ID: id, Majors: majors}

	err = db.QueryRow("SELECT nim, name, major_id FROM students WHERE id = ?", id).
		Scan(&page.Form.NIM, &page.Form.Name, &page.Form.MajorID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Student not found.", http.StatusNotFound)
		return
	} else if err != nil {
		log.Println(err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodPost {
		page.Form = formFromRequest(r)
		if msg := validateStudent(page.Form); msg != "" {
			page.Error = msg
		} else if _, err := db.Exec("UPDATE students SET nim = ?, name = ?, major_id = ? WHERE id = ?",
			page.Form.NIM, page.Form.Name, page.Form.MajorID, id); err != nil {
			page.Error = saveError(err)
		} else {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
	}
	tpl.ExecuteTemplate(w, "edit.html", page)
}

func deleteHandler(w http.ResponseWriter, r *http.Request, s Session) {
	id, _ := strconv.Atoi(r.PostFormValue("id")) // from the POST body, not the address
	if id > 0 {
		if _, err := db.Exec("DELETE FROM students WHERE id = ?", id); err != nil {
			log.Println(err)
		}
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
