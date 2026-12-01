package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
)

type User struct {
	Id   string
	Name string
}

var users = map[string]*User{
	"1": {Id: "1", Name: "john"},
	"2": {Id: "2", Name: "ross"},
}

func getUser(id string) *User {
	user, ok := users[id]
	if !ok {
		panic("user not found")
	}
	return user
}
func userHandler(w http.ResponseWriter, r *http.Request) {
	/*defer func() {
		if rec := recover(); rec != nil {
			slog.Error("panic recovered ", "err", rec, "stack", string(debug.Stack()), "path", r.URL.Path)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	}()*/
	id := r.URL.Query().Get("id")
	u := getUser(id)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(u.Name + "\n"))
}
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("Panic recovered",
					"err", rec,
					"stack", string(debug.Stack()),
					"path", r.URL.Path)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func main() {
	http.HandleFunc("/user", userHandler)
	fmt.Println("Server is  listing on http://127.0.0.1:8080")
	err := http.ListenAndServe("localhost:8080", Recover(http.DefaultServeMux))
	if err != nil {
		panic(err)
	}
}
