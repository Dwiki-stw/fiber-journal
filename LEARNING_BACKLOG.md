## 2025-08-28 – Penggunaan Pointer Sebagai Parameter dan Return [Go][Backend] 🟢
**Situasi:**
Proses pembuatan interface JournalRepository dan JournalService, di dalamnya terdapat beberapa fungsi yang menggunakan pointer sebagai parameter dan return

**Pertanyaan Utama:**
- kondisi seperti apa yang mengharuskan parameter sebagai pointer?
- kondisi seperti apa yang mengharuskan return sebagai pointer?

**Cuplikan Kode / Output Relevan:**
\`\`\`Go
domain/journal.go

Contoh:
- Create(ctx context.Context, journal *model.Journal) error (line 10)
- CreateJournal(ctx context.Context, req  *dto.CreateJournalRequest) (dto.JournalResponse, error) (line 18)
\`\`\`

**Kesimpulan Jawaban:**
Ringkasan solusi atau insight utama

**Catatan Follow-up:**
Hal yang masih perlu ditindaklanjuti atau diuji

## 2025-08-28 – Penggunaan WithContext() gorm.DB [Go][Backend] 🟢
**Situasi:**
Saat mengimplementasikan Journal repository yang berisi fungsi-fungsi CRUD, ternyata penambahan method Withcontext() hanya opsional, bukan sebuah keharusan.

**Pertanyaan Utama:**
- Kondisi seperti apa yang mewajibkan penggunaan WithContext()?
- Apa fungsi context secara umum?

**Cuplikan Kode / Output Relevan:**
\`\`\`Go
repository/journal.go

func (j *journal) Create(ctx context.Context, journal *model.Journal) error {
	return j.db.Create(journal).Error
} (line 20)
\`\`\`

**Kesimpulan Jawaban:**
Ringkasan solusi atau insight utama

**Catatan Follow-up:**
Hal yang masih perlu ditindaklanjuti atau diuji