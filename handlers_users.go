package main

import (
	"log"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UserRow struct {
	ID       int
	Username string
	Role     string
}

type UsersPage struct {
	User    Session
	Users   []UserRow
	Message string
	Success bool
}

// usersHandler lists users and lets an admin add new ones (admin only, see main.go).
func usersHandler(w http.ResponseWriter, r *http.Request, s Session) {
	page := UsersPage{User: s}

	if r.Method == http.MethodPost {
		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")
		role := r.FormValue("role")

		switch {
		case username == "" || len(username) > 50:
			page.Message = "Username is required (max 50 characters)."
		case len(password) < 6:
			page.Message = "Password must be at least 6 characters."
		case len(password) > 72: // bcrypt only uses the first 72 bytes
			page.Message = "Password is too long (max 72 characters)."
		case role != "admin" && role != "staff": // the dropdown can be changed in DevTools
			page.Message = "Invalid role."
		default:
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				log.Println(err)
				page.Message = "Server error."
				break
			}
			if _, err := db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)",
				username, string(hash), role); err != nil {
				if mysqlErrNo(err) == 1062 {
					page.Message = "Username is already taken."
				} else {
					log.Println(err)
					page.Message = "Could not save the user."
				}
			} else {
				page.Message = "User added successfully."
				page.Success = true
			}
		}
	}

	rows, err := db.Query("SELECT id, username, role FROM users ORDER BY id")
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var u UserRow
		if err := rows.Scan(&u.ID, &u.Username, &u.Role); err != nil {
			log.Println(err)
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}
		page.Users = append(page.Users, u)
	}
	tpl.ExecuteTemplate(w, "users.html", page)
}
