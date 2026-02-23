package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	mathrand "math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type User struct {
	Username string
	Email    string
	Password string
}

type Card struct {
	PokemonID int
	Name      string
	SpriteURL string
}

var (
	mu sync.Mutex

	users       = map[string]User{}
	sessions    = map[string]string{}
	collections = map[string][]Card{}

	tplAuth = template.Must(template.ParseFiles("auth.html"))
	tplDash = template.Must(template.ParseFiles("dashboard.html"))
)

type AuthPageData struct {
	Msg  string
	Mode string
}

type DashboardData struct {
	Username   string
	Email      string
	TotalCards int
	Cards      []Card
}

func main() {
	mathrand.Seed(time.Now().UnixNano())

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/auth?mode=login", http.StatusSeeOther)
	})

	http.HandleFunc("/auth", authPage)
	http.HandleFunc("/register", register)
	http.HandleFunc("/login", login)
	http.HandleFunc("/dashboard", dashboard)
	http.HandleFunc("/logout", logout)
	http.HandleFunc("/open-pack", openPack)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	log.Println("http://localhost:8080/auth?mode=login")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func authPage(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("mode")
	if mode != "register" {
		mode = "login"
	}
	_ = tplAuth.Execute(w, AuthPageData{Mode: mode})
}

func dashboard(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(r)
	if !ok {
		http.Redirect(w, r, "/auth?mode=login", http.StatusSeeOther)
		return
	}

	mu.Lock()
	cards := collections[u.Email]
	mu.Unlock()

	_ = tplDash.Execute(w, DashboardData{
		Username:   u.Username,
		Email:      u.Email,
		TotalCards: len(cards),
		Cards:      cards,
	})
}

func register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/auth?mode=register", http.StatusSeeOther)
		return
	}

	_ = r.ParseForm()

	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	if username == "" || email == "" || password == "" {
		_ = tplAuth.Execute(w, AuthPageData{Mode: "register", Msg: "Inscription invalide"})
		return
	}

	mu.Lock()
	if _, exists := users[email]; exists {
		mu.Unlock()
		_ = tplAuth.Execute(w, AuthPageData{Mode: "register", Msg: "Email déjà utilisé"})
		return
	}

	users[email] = User{
		Username: username,
		Email:    email,
		Password: password,
	}

	sid := newSessionID()
	sessions[sid] = email
	mu.Unlock()

	setSession(w, sid)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/auth?mode=login", http.StatusSeeOther)
		return
	}

	_ = r.ParseForm()

	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	mu.Lock()
	u, ok := users[email]
	mu.Unlock()

	if !ok || u.Password != password {
		_ = tplAuth.Execute(w, AuthPageData{Mode: "login", Msg: "Identifiant invalide"})
		return
	}

	mu.Lock()
	sid := newSessionID()
	sessions[sid] = email
	mu.Unlock()

	setSession(w, sid)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func logout(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("session_id")
	if err == nil && c.Value != "" {
		mu.Lock()
		delete(sessions, c.Value)
		mu.Unlock()
	}
	clearSession(w)
	http.Redirect(w, r, "/auth?mode=login", http.StatusSeeOther)
}

func openPack(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	u, ok := currentUser(r)
	if !ok {
		http.Redirect(w, r, "/auth?mode=login", http.StatusSeeOther)
		return
	}

	var newCards []Card

	// Generation des 3 cartes par booster (appel de l'API 3 fois car une requete dans l'API = 1 carte donc 3 appel pour 3 carte)
	for i := 0; i < 3; i++ {
		id := mathrand.Intn(1025) + 1

		card, err := fetchPokemon(id)
		if err != nil {
			continue
		}

		newCards = append(newCards, card)
	}

	mu.Lock()
	collections[u.Email] = append(collections[u.Email], newCards...)
	mu.Unlock()

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

type pokeAPIResponse struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Sprites struct {
		FrontDefault string `json:"front_default"`
	} `json:"sprites"`
}

func fetchPokemon(id int) (Card, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + strconv.Itoa(id)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return Card{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Card{}, fmt.Errorf("API error")
	}

	var data pokeAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return Card{}, err
	}

	return Card{
		PokemonID: data.ID,
		Name:      data.Name,
		SpriteURL: data.Sprites.FrontDefault,
	}, nil
}

func newSessionID() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func setSession(w http.ResponseWriter, sessionID string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
}

func currentUser(r *http.Request) (User, bool) {
	c, err := r.Cookie("session_id")
	if err != nil || c.Value == "" {
		return User{}, false
	}

	mu.Lock()
	email, ok := sessions[c.Value]
	if !ok {
		mu.Unlock()
		return User{}, false
	}
	u := users[email]
	mu.Unlock()

	return u, true
}
