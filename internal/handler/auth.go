package handler

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/bilaaah/SeduhPoin/internal/model"
	"github.com/bilaaah/SeduhPoin/internal/service"
)

type AuthForm struct {
	User  model.User
	Nama  string
	Email string
	Role  string
	Error string
}

type AuthHandler struct {
	Svc          *service.AuthService
	View         *Renderer
	CookieSecure bool
	Limiter      *LimitLogin
}

// LimitLogin membatasi percobaan login gagal per alamat IP + email supaya
// password tidak bisa ditebak dengan mencoba kombinasi berulang.
type LimitLogin struct {
	mu      sync.Mutex
	catatan map[string]*riwayatLogin
}

type riwayatLogin struct {
	gagal   int
	reset   time.Time
	terkunci time.Time
}

const (
	maksPercobaanLogin = 5
	jendelaLogin       = 15 * time.Minute
)

func NewLimitLogin() *LimitLogin {
	return &LimitLogin{catatan: make(map[string]*riwayatLogin)}
}

// adaKunci mengembalikan sisa waktu terkunci untuk kunci tertentu.
func (l *LimitLogin) adaKunci(kunci string) (bool, time.Duration) {
	if l == nil {
		return false, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	r, ok := l.catatan[kunci]
	if !ok {
		return false, 0
	}
	if time.Now().Before(r.terkunci) {
		return true, time.Until(r.terkunci)
	}
	return false, 0
}

// catatGagal menambah hitungan kegagalan; mengembalikan true bila kunci masuk
// masa terkunci.
func (l *LimitLogin) catatGagal(kunci string) bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	sekarang := time.Now()
	r, ok := l.catatan[kunci]
	if !ok || sekarang.After(r.reset) {
		r = &riwayatLogin{reset: sekarang.Add(jendelaLogin)}
		l.catatan[kunci] = r
	}
	r.gagal++
	if r.gagal >= maksPercobaanLogin {
		r.terkunci = sekarang.Add(jendelaLogin)
		return true
	}
	return false
}

// catatSukses menghapus riwayat kegagalan kunci tersebut.
func (l *LimitLogin) catatSukses(kunci string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.catatan, kunci)
}

func (h *AuthHandler) FormRegister(w http.ResponseWriter, r *http.Request) {
	h.View.Tampil(w, "auth/register.html", AuthForm{Role: "MEMBER"})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	f := AuthForm{
		Nama:  r.PostFormValue("nama"),
		Email: r.PostFormValue("email"),
		Role:  "MEMBER",
	}

	err := h.Svc.Register(
		r.Context(),
		f.Nama,
		f.Email,
		r.PostFormValue("password"),
		"MEMBER",
	)

	var ve *service.ValidasiError

	switch {
	case err == nil:
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return

	case errors.As(err, &ve):
		f.Error = ve.Pesan

	case errors.Is(err, model.ErrEmailTerpakai):
		f.Error = "Email sudah terdaftar"

	default:
		gagal(w, err)
		return
	}

	w.WriteHeader(http.StatusBadRequest)
	h.View.Tampil(w, "auth/register.html", f)
}

func (h *AuthHandler) FormLogin(w http.ResponseWriter, r *http.Request) {
	h.View.Tampil(w, "auth/login.html", AuthForm{})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	email := r.PostFormValue("email")
	// RemoteAddr memuat nomor port yang berubah tiap koneksi, jadi hanya
	// bagian IP yang dipakai sebagai kunci pembatasan.
	ip := r.RemoteAddr
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		ip = host
	}
	kunci := ip + "|" + strings.ToLower(strings.TrimSpace(email))

	if terkunci, sisa := h.Limiter.adaKunci(kunci); terkunci {
		w.WriteHeader(http.StatusTooManyRequests)
		h.View.Tampil(w, "auth/login.html", AuthForm{
			Email: email,
			Error: fmt.Sprintf("Terlalu banyak percobaan login. Coba lagi dalam %d menit.", int(sisa.Round(time.Minute)/time.Minute)),
		})
		return
	}

	token, err := h.Svc.Login(
		r.Context(),
		email,
		r.PostFormValue("password"),
	)

	if errors.Is(err, model.ErrLoginGagal) {
		h.Limiter.catatGagal(kunci)

		w.WriteHeader(http.StatusUnauthorized)

		h.View.Tampil(w, "auth/login.html", AuthForm{
			Email: email,
			Error: "Email atau password salah",
		})

		return
	}

	if err != nil {
		gagal(w, err)
		return
	}

	h.Limiter.catatSukses(kunci)

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		MaxAge:   7 * 24 * 60 * 60, // 7 hari
		HttpOnly: true,             // tidak bisa dibaca JavaScript
		Secure:   h.CookieSecure,   // true di production (HTTPS)
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session"); err == nil {
		if err := h.Svc.Logout(r.Context(), c.Value); err != nil {
			log.Printf("logout: %v", err)
		}
	}

	// Atribut cookie harus sama dengan saat dibuat, supaya browser benar-benar
	// menghapus cookie session (bukan hanya mengosongkan nilainya).
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

