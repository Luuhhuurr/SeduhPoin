package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bilaaah/SeduhPoin/internal/middleware"
	"github.com/bilaaah/SeduhPoin/internal/model"
	"github.com/bilaaah/SeduhPoin/internal/repository"
)

type AdminHandler struct {
	Repo *repository.AdminRepo
	View *Renderer
}

type CabangPage struct {
	User   model.User
	Cabang []model.Cabang
	Edit   model.Cabang
	Mode   string
}

func (h *AdminHandler) Cabang(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		id, _ := strconv.Atoi(r.FormValue("id"))
		nama := strings.TrimSpace(r.FormValue("nama"))
		alamat := strings.TrimSpace(r.FormValue("alamat"))
		telepon := strings.TrimSpace(r.FormValue("telepon"))
		aktif := r.FormValue("aktif") == "1" || r.FormValue("aktif") == "on" || (id == 0 && r.FormValue("aktif") != "0")

		if id > 0 {
			if nama == "" || alamat == "" {
				http.Error(w, "Nama dan alamat cabang wajib diisi", http.StatusBadRequest)
				return
			}
			if err := h.Repo.UbahCabang(r.Context(), model.Cabang{
				ID:      id,
				Nama:    nama,
				Alamat:  alamat,
				Telepon: telepon,
				Aktif:   aktif,
			}); err != nil {
				gagal(w, err)
				return
			}
		} else {
			kode := strings.ToUpper(strings.TrimSpace(r.FormValue("kode")))
			if kode == "" || nama == "" || alamat == "" {
				http.Error(w, "Kode, nama, dan alamat cabang wajib diisi", http.StatusBadRequest)
				return
			}
			if err := h.Repo.TambahCabang(r.Context(), model.Cabang{
				Kode:    kode,
				Nama:    nama,
				Alamat:  alamat,
				Telepon: telepon,
				Aktif:   true,
			}); err != nil {
				gagal(w, err)
				return
			}
		}
		http.Redirect(w, r, "/cabang", http.StatusSeeOther)
		return
	}

	list, err := h.Repo.Cabang(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	u, _ := middleware.UserDari(r.Context())

	page := CabangPage{User: u, Cabang: list, Mode: "list"}
	if r.URL.Query().Get("action") == "tambah" {
		page.Mode = "tambah"
	} else if editID, _ := strconv.Atoi(r.URL.Query().Get("edit")); editID > 0 {
		for _, c := range list {
			if c.ID == editID {
				page.Edit = c
				page.Mode = "edit"
				break
			}
		}
	}
	h.View.Tampil(w, "cabang.html", page)
}

func (h *AdminHandler) ToggleCabang(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	if id > 0 {
		_ = h.Repo.ToggleCabang(r.Context(), id)
	}
	http.Redirect(w, r, "/cabang", http.StatusSeeOther)
}

type MemberPage struct {
	User   model.User
	Member []model.Member
	Edit   model.Member
	Mode   string
}

func (h *AdminHandler) Member(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		id, _ := strconv.Atoi(r.FormValue("id"))
		nama := strings.TrimSpace(r.FormValue("nama"))
		noHP := strings.TrimSpace(r.FormValue("no_hp"))
		email := strings.TrimSpace(r.FormValue("email"))
		alamat := strings.TrimSpace(r.FormValue("alamat"))
		aktif := r.FormValue("aktif") == "1" || r.FormValue("aktif") == "on" || (id == 0 && r.FormValue("aktif") != "0")

		if id > 0 {
			if nama == "" || noHP == "" {
				http.Error(w, "Nama dan nomor HP member wajib diisi", http.StatusBadRequest)
				return
			}
			if email != "" {
				dipakai, err := h.Repo.EmailMemberDipakai(r.Context(), email, id)
				if err != nil {
					gagal(w, err)
					return
				}
				if dipakai {
					http.Error(w, "Email tersebut sudah dipakai member lain", http.StatusBadRequest)
					return
				}
			}
			if err := h.Repo.UbahMember(r.Context(), model.Member{
				ID:     id,
				Nama:   nama,
				NoHP:   noHP,
				Email:  email,
				Alamat: alamat,
				Aktif:  aktif,
			}); err != nil {
				gagal(w, err)
				return
			}
		} else {
			nomor := strings.ToUpper(strings.TrimSpace(r.FormValue("nomor")))
			if nomor == "" || nama == "" || noHP == "" {
				http.Error(w, "Nomor member, nama, dan nomor HP wajib diisi", http.StatusBadRequest)
				return
			}
			if email != "" {
				dipakai, err := h.Repo.EmailMemberDipakai(r.Context(), email, 0)
				if err != nil {
					gagal(w, err)
					return
				}
				if dipakai {
					http.Error(w, "Email tersebut sudah dipakai member lain", http.StatusBadRequest)
					return
				}
			}
			if err := h.Repo.TambahMember(r.Context(), model.Member{
				Nomor:  nomor,
				Nama:   nama,
				NoHP:   noHP,
				Email:  email,
				Alamat: alamat,
			}); err != nil {
				gagal(w, err)
				return
			}
		}
		http.Redirect(w, r, "/member", http.StatusSeeOther)
		return
	}

	list, err := h.Repo.Member(r.Context())
	if err != nil {
		gagal(w, err)
		return
	}
	u, _ := middleware.UserDari(r.Context())

	page := MemberPage{User: u, Member: list, Mode: "list"}
	if r.URL.Query().Get("action") == "tambah" {
		page.Mode = "tambah"
	} else if editID, _ := strconv.Atoi(r.URL.Query().Get("edit")); editID > 0 {
		for _, m := range list {
			if m.ID == editID {
				page.Edit = m
				page.Mode = "edit"
				break
			}
		}
	}
	h.View.Tampil(w, "member.html", page)
}

func (h *AdminHandler) ToggleMember(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	if id > 0 {
		_ = h.Repo.ToggleMember(r.Context(), id)
	}
	http.Redirect(w, r, "/member", http.StatusSeeOther)
}

func (h *AdminHandler) TogglePromo(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	if id > 0 {
		_ = h.Repo.TogglePromo(r.Context(), id)
	}
	http.Redirect(w, r, "/promo", http.StatusSeeOther)
}

func (h *AdminHandler) Promo(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		// Target promo boleh banyak (satu promo untuk beberapa produk,
		// kategori, atau cabang), jadi form dibaca lewat r.Form yang
		// menyimpan semua nilai untuk satu nama field.
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Data promo tidak valid", http.StatusBadRequest)
			return
		}

		// Parsing tanggal (format YYYY-MM-DD atau fallback YYYY-MM-DDTHH:MM)
		mulaiStr := r.FormValue("mulai")
		berakhirStr := r.FormValue("berakhir")

		a, errA := time.Parse("2006-01-02", mulaiStr)
		if errA != nil {
			a, _ = time.Parse("2006-01-02T15:04", mulaiStr)
		}

		b, errB := time.Parse("2006-01-02", berakhirStr)
		if errB != nil {
			b, _ = time.Parse("2006-01-02T15:04", berakhirStr)
		} else {
			// Jika format tanggal saja, set jam berakhir ke akhir hari (23:59:59)
			b = b.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		}

		if r.FormValue("nama") == "" || a.IsZero() || b.IsZero() || !b.After(a) || angka(r.FormValue("nilai")) < 0 || angka(r.FormValue("minimal")) < 0 {
			http.Error(w, "Data promo atau periode tanggal tidak valid", http.StatusBadRequest)
			return
		}
		jenis := strings.ToUpper(strings.TrimSpace(r.FormValue("jenis")))
		nilai := angka(r.FormValue("nilai"))
		produkIDs := bacaTargetID(r.Form["produk_id"])
		kategoriIDs := bacaTargetID(r.Form["kategori_id"])
		cabangIDs := bacaTargetID(r.Form["cabang_id"])

		// Validasi per jenis promo: target dan nilai harus sesuai jenisnya,
		// kalau tidak promo tersimpan tapi tidak pernah berlaku saat POS.
		switch jenis {
		case "PERSENTASE_PRODUK":
			if nilai < 1 || nilai > 100 {
				http.Error(w, "Persentase diskon produk harus antara 1 sampai 100", http.StatusBadRequest)
				return
			}
			if len(produkIDs) == 0 {
				http.Error(w, "Promo diskon produk wajib memilih minimal 1 target produk", http.StatusBadRequest)
				return
			}
		case "BUY2_GET1":
			if len(kategoriIDs) == 0 {
				http.Error(w, "Promo beli 2 gratis 1 wajib memilih minimal 1 target kategori", http.StatusBadRequest)
				return
			}
		case "POTONGAN_MIN_BELANJA":
			if nilai <= 0 {
				http.Error(w, "Nominal potongan harus lebih besar dari 0", http.StatusBadRequest)
				return
			}
		case "VOUCHER":
			if nilai <= 0 {
				http.Error(w, "Nominal voucher harus lebih besar dari 0", http.StatusBadRequest)
				return
			}
		default:
			http.Error(w, "Jenis promo tidak valid", http.StatusBadRequest)
			return
		}

		promoID := angka(r.FormValue("id"))
		kode := strings.ToUpper(strings.TrimSpace(r.FormValue("kode")))
		if kode == "" {
			http.Error(w, "Kode promo wajib diisi", http.StatusBadRequest)
			return
		}
		dipakai, err := h.Repo.KodePromoDipakai(r.Context(), kode, promoID)
		if err != nil {
			gagal(w, err)
			return
		}
		if dipakai {
			http.Error(w, "Kode promo tersebut sudah dipakai promo lain", http.StatusBadRequest)
			return
		}
		x := model.Promo{
			ID:          promoID,
			Kode:        kode,
			Nama:        r.FormValue("nama"),
			Jenis:       jenis,
			Nilai:       angka(r.FormValue("nilai")),
			Minimal:     angka(r.FormValue("minimal")),
			Maksimal:    angka(r.FormValue("maksimal")),
			CabangIDs:   cabangIDs,
			ProdukIDs:   produkIDs,
			KategoriIDs: kategoriIDs,
			MulaiJam:    r.FormValue("mulai_jam"),
			BerakhirJam: r.FormValue("berakhir_jam"),
			Mulai:       a,
			Berakhir:    b,
		}

		if promoID > 0 {
			if e := h.Repo.UbahPromo(r.Context(), x); e != nil {
				gagalValidasi(w, e)
				return
			}
		} else {
			if e := h.Repo.TambahPromo(r.Context(), x); e != nil {
				gagalValidasi(w, e)
				return
			}
		}
		http.Redirect(w, r, "/promo", http.StatusSeeOther)
		return
	}
	x, e := h.Repo.Promo(r.Context())
	if e != nil {
		gagal(w, e)
		return
	}
	p, e := h.Repo.Produk(r.Context())
	if e != nil {
		gagal(w, e)
		return
	}
	k, e := h.Repo.Kategori(r.Context())
	if e != nil {
		gagal(w, e)
		return
	}
	c, e := h.Repo.Cabang(r.Context())
	if e != nil {
		gagal(w, e)
		return
	}

	editID := angka(r.URL.Query().Get("edit"))
	var editPromo model.Promo
	mode := "list"
	if r.URL.Query().Get("action") == "tambah" {
		mode = "tambah"
	} else if editID > 0 {
		for _, item := range x {
			if item.ID == editID {
				editPromo = item
				mode = "edit"
				break
			}
		}
	}

	u, _ := middleware.UserDari(r.Context())
	h.View.Tampil(w, "promo.html", struct {
		User     model.User
		Promo    []model.Promo
		Produk   []model.Produk
		Kategori []model.Kategori
		Cabang   []model.Cabang
		Edit     model.Promo
		Mode     string
	}{u, x, p, k, c, editPromo, mode})
}

func (h *AdminHandler) Voucher(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		voucherID := angka(r.FormValue("id"))
		kuota := angka(r.FormValue("kuota"))
		if kuota <= 0 {
			http.Error(w, "Kuota voucher harus lebih besar dari 0", http.StatusBadRequest)
			return
		}

		if voucherID > 0 {
			if e := h.Repo.UbahVoucher(r.Context(), voucherID, kuota); e != nil {
				gagalValidasi(w, e)
				return
			}
		} else {
			if angka(r.FormValue("promo_id")) <= 0 || r.FormValue("kode") == "" {
				http.Error(w, "Promo dan kode voucher wajib diisi", http.StatusBadRequest)
				return
			}
			if e := h.Repo.TambahVoucher(r.Context(), model.Voucher{PromoID: angka(r.FormValue("promo_id")), Kode: r.FormValue("kode"), Kuota: kuota}); e != nil {
				gagalValidasi(w, e)
				return
			}
		}
		http.Redirect(w, r, "/voucher", http.StatusSeeOther)
		return
	}
	x, e := h.Repo.Voucher(r.Context())
	if e != nil {
		gagal(w, e)
		return
	}
	semuaPromo, _ := h.Repo.Promo(r.Context())
	var promoVoucher []model.Promo
	for _, pItem := range semuaPromo {
		if pItem.Jenis == "VOUCHER" && pItem.Aktif {
			promoVoucher = append(promoVoucher, pItem)
		}
	}

	editID := angka(r.URL.Query().Get("edit"))
	var editVoucher model.Voucher
	mode := "list"
	if r.URL.Query().Get("action") == "tambah" {
		mode = "tambah"
	} else if editID > 0 {
		for _, item := range x {
			if item.ID == editID {
				editVoucher = item
				mode = "edit"
				break
			}
		}
	}

	u, _ := middleware.UserDari(r.Context())
	h.View.Tampil(w, "voucher.html", struct {
		User    model.User
		Voucher []model.Voucher
		Promo   []model.Promo
		Edit    model.Voucher
		Mode    string
	}{u, x, promoVoucher, editVoucher, mode})
}

func (h *AdminHandler) HapusVoucher(w http.ResponseWriter, r *http.Request) {
	id := angka(r.PathValue("id"))
	if id > 0 {
		_ = h.Repo.HapusVoucher(r.Context(), id)
	}
	http.Redirect(w, r, "/voucher", http.StatusSeeOther)
}

func angka(s string) int { n, _ := strconv.Atoi(s); return n }

// bacaTargetID mengubah daftar nilai form menjadi daftar ID target promo.
// Nilai yang bukan angka, nol, atau duplikat diabaikan.
func bacaTargetID(nilai []string) []int {
	var out []int
	seen := make(map[int]bool, len(nilai))
	for _, v := range nilai {
		id, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil || id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
