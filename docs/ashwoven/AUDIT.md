# Ashwoven · 01 / Audit fondasi
14 Desember 2026 · [Desain game](GDD.md) · [Teknis](TECHNICAL.md) · [Tahapan](ROADMAP.md)

**Keputusan rilis: lanjutkan prototipe lokal, tunda akses publik.** Basis `satu@30aa271` memiliki mesin permainan dan API. `fix/backend-turn-safety@5199be3` adalah kandidat terpisah (32 file berubah). Dokumen ini tidak menggabungkan keduanya.

## Batas dan reproduksi

Inventaris pohon sumber, 167 file Go di basis dan 173 di kandidat, pemeriksaan registrasi route, wiring, model, jalur turn dan penyimpanan berisiko, serta pengujian paket. Ini audit kesiapan fitur dan konsistensi data. Tidak ada pengujian penetrasi, akun produksi, provider berbayar, pengukuran biaya nyata atau verifikasi seluruh kombinasi aturan. Jumlah tes menghitung event pass tingkat atas tanpa subtest.

| Revisi | Perintah di root checkout terpisah | Hasil |
|---|---|---|
| satu | `go test -count=1 -json ./...` dan `go vet ./...` | 728 lulus, vet bersih |
| fix | `go vet -tags=integration ./...` dan `go test -json -count=1 -race -tags=integration ./...` | 762 lulus, vet bersih |

Go 1.24.6 Linux. Untuk baris kedua gunakan MONGODB_TEST_URI khusus replica set lokal sekali pakai, tunggu primary dan verifikasi koneksi dahulu. Percobaan pertama gagal saat menyiapkan database. Hasil tabel berasal dari pengulangan pada instance baru. Selisih hitungan mencakup perubahan tag serta kode. Jangan gunakan data pemain.

## Temuan prioritas

| Prioritas | Bukti dan risiko | Tindakan dan bukti penutupan |
|---|---|---|
| P0 publik | Basis [server.go](../../internal/api/server.go) tidak memisahkan pemilik. Kandidat middleware/access.go memeriksa token operator global dan membatasi badan 1 MiB. Pemegang token menguasai seluruh campaign. | API privat. Gateway dengan identitas dan pemeriksaan owner di tiap objek anak. Uji dua akun, akses lintas save ditolak tanpa membocorkan isi atau rahasia DM. |
| P0 integritas | Di basis [turn.go](../../internal/application/turn/turn.go) update HP sekitar 950 dan inventaris sekitar 1204 terpisah dari AppendEvent sekitar 892 dalam alur panggilan. Gangguan narasi dapat meninggalkan efek tanpa catatan. | Kandidat menunda penulisan, memeriksa revisi dan sesi aktif, lalu menjalankan CommitTurn bersama event. Verifikasi rollback, replay dan migrasi replica set sebelum adopsi. |
| P1 combat | Kandidat internal/application/encounter/encounter.go 530–567 memanggil persistTarget, SaveEncounterState lalu narasi dan log secara terpisah. Gangguan setelah HP berpotensi meninggalkan reaksi tersedia. Ini risiko dari urutan kode, belum direproduksi lewat injeksi kegagalan. | Satu transaksi untuk HP, efek, penggunaan reaksi, revisi dan catatan mekanis. Uji gagal di setiap batas dan retry setelah respons hilang. |
| P1 paralelisme | CampaignWriter memakai sync.Map lokal proses. Dedup /actions kandidat bergantung pada header opsional dan masa simpan event. Penagihan AI berada di luar transaksi. | Satu instance dahulu. Catatan operasi tahan lama per save sebelum scale out. Uji dua worker, key sama dan payload berbeda. |
| P1 pemulihan | Penyimpanan campaign berjalan tidak menyediakan riwayat snapshot pemain. Event naratif saja belum menjamin rekonstruksi dunia. | Uji save bercabang, pemulihan RNG, tugas terjadwal dan NPC tanpa menimpa asal. |
| P2 pemeliharaan | [CLAUDE.md](../../CLAUDE.md) menyebut fase awal, tetapi route aktual mencakup memori, combat dan story. turn.go merangkap banyak tanggung jawab. | Ikuti handler dan tes aktual. Tambah tes karakterisasi sebelum memisah validasi, resolusi, pembuatan event dan penyimpanan satu per satu. |

## Peta fitur

Status tersedia berarti ada jalur atau definisi yang dapat ditelusuri. Katalog tidak menjamin efek lengkap. Parsial berarti ada komponen dasar. Usulan berarti belum ditemukan alur ujung ke ujung.

| Area | Bukti dalam internal/ | Status dan celah ke desain |
|---|---|---|
| Kampanye, sesi, jurnal | api/handlers/campaign_handler.go, session_handler.go | Tersedia untuk administrasi dan kelanjutan sesi aktif. Slot manual dan autosave terpisah masih usulan. |
| Pembuatan tokoh | domain/models/class.go, race.go, background.go, skills.go, creation.go | 12 kelas, 40 subkelas, 14 ras, 13 latar, 18 keahlian. Belum ada pemilih visual atau unggahan ekspresi. |
| Perkembangan | domain/models/progression.go, levelup.go, rest.go | XP hingga 20, rest dan level-up tersedia. Ascension terpisah masih usulan. |
| Aksi, dadu, duel | application/turn, application/encounter, domain/{combat,dice,rules} | Ada resolusi, peluang, inisiatif, efek dan reaksi. Belum ada renderer dadu atau jaminan atomisitas semua command. |
| Konten | domain/models/monsters_srd.go, spells_srd.go | 12 monster dan 126 definisi mantra. Resurrection dan True Resurrection berstatus utility. Belum ada siklus jiwa permanen. |
| NPC dan cerita | domain/models/npc.go, application/{story,memory}, infrastructure/ai | Kepribadian, motivasi, ingatan, lokasi, thread, arc, konsekuensi dan ringkasan tersedia. Penolakan companion berbasis preferensi serta model pengetahuan perlu perluasan. |
| Dunia dan ekonomi | domain/models/Settings.go, location.go, currency.go, items.go | Faksi, tempat, uang dan item sebagai landasan. Simulasi lintas benua, suksesi, harga dinamis, bisnis, kepemilikan wilayah dan diplomasi belum lengkap. |
| Kehidupan | rest.go, npc.go | Camp sosial, pernikahan, kehamilan, keluarga, rumah, warisan dan perjanjian ilahi masih usulan. |
| Operasional AI | cmd/server/main.go, infrastructure/ai/{budget,cache,stub}.go | Provider, fallback, pembatas permintaan dan cache tersedia. Belum ada bukti biaya per sesi dari invoice. |
| Web | root, cmd/server, api/server.go | Belum ditemukan frontend pemain di kedua snapshot. Atlas visual merupakan referensi lokal. |

## Indeks API → tampilan

73 route game di bawah `/api/v1` ditambah satu pemeriksaan kesehatan. Panel pengelola harus dipisahkan dari pemain. Tabel di bawah berasal dari deklarasi route basis. Uji kontrak handler lagi setelah revisi berubah.

| Operasi | Panel terkait |
|---|---|
| `POST /api/v1/campaigns` | Dunia |
| `GET /api/v1/campaigns` | Lanjutkan |
| `GET /api/v1/campaigns/:id` | Lanjutkan |
| `PUT /api/v1/campaigns/:id` | Dunia |
| `DELETE /api/v1/campaigns/:id` | Dunia |
| `POST /api/v1/campaigns/:id/characters` | Penampilan, Kelas, Ras, Latar, Atribut, Keahlian |
| `GET /api/v1/campaigns/:id/characters` | Rombongan |
| `GET /api/v1/campaigns/:id/characters/:char_id` | Atribut, Keahlian, Rombongan, Perbekalan |
| `PUT /api/v1/campaigns/:id/characters/:char_id` | Penampilan, Rombongan, Perbekalan |
| `DELETE /api/v1/campaigns/:id/characters/:char_id` | Rombongan |
| `POST /api/v1/campaigns/:id/characters/:char_id/rest` | Istirahat |
| `POST /api/v1/campaigns/:id/characters/:char_id/level-up` | Kelas, Kemajuan |
| `POST /api/v1/campaigns/:id/monsters` | Bestiari |
| `GET /api/v1/campaigns/:id/monsters` | Bestiari |
| `POST /api/v1/campaigns/:id/monsters/seed` | Bestiari |
| `GET /api/v1/campaigns/:id/monsters/:monster_id` | Bestiari |
| `PUT /api/v1/campaigns/:id/monsters/:monster_id` | Bestiari |
| `DELETE /api/v1/campaigns/:id/monsters/:monster_id` | Bestiari |
| `POST /api/v1/campaigns/:id/sessions` | Kelola sesi |
| `GET /api/v1/campaigns/:id/sessions` | Lanjutkan, Kelola sesi |
| `GET /api/v1/campaigns/:id/sessions/active` | Lanjutkan, Kelola sesi |
| `GET /api/v1/campaigns/:id/sessions/:session_id` | Lanjutkan, Kelola sesi |
| `PUT /api/v1/campaigns/:id/sessions/:session_id` | Kelola sesi |
| `DELETE /api/v1/campaigns/:id/sessions/:session_id` | Kelola sesi |
| `POST /api/v1/campaigns/:id/sessions/:session_id/start` | Kelola sesi |
| `POST /api/v1/campaigns/:id/sessions/:session_id/end` | Kelola sesi |
| `POST /api/v1/campaigns/:id/sessions/:session_id/events` | Kronik |
| `GET /api/v1/campaigns/:id/sessions/:session_id/events` | Kronik |
| `GET /api/v1/campaigns/:id/events/recent` | Kronik |
| `POST /api/v1/campaigns/:id/actions` | Perbekalan, Meja permainan, Aksi, Mantra |
| `POST /api/v1/campaigns/:id/encounters` | Pertemuan |
| `GET /api/v1/campaigns/:id/encounters` | Pertemuan |
| `GET /api/v1/campaigns/:id/encounters/active` | Pertemuan |
| `GET /api/v1/campaigns/:id/encounters/:encounter_id` | Pertemuan, Kondisi |
| `DELETE /api/v1/campaigns/:id/encounters/:encounter_id` | Pertemuan |
| `GET /api/v1/campaigns/:id/encounters/:encounter_id/stats` | Hasil |
| `POST /api/v1/campaigns/:id/encounters/:encounter_id/combatants` | Pertemuan |
| `POST /api/v1/campaigns/:id/encounters/:encounter_id/initiative` | Inisiatif |
| `POST /api/v1/campaigns/:id/encounters/:encounter_id/next-turn` | Inisiatif |
| `POST /api/v1/campaigns/:id/encounters/:encounter_id/resolve-turn` | Inisiatif, Mantra, Kondisi, Giliran |
| `POST /api/v1/campaigns/:id/encounters/:encounter_id/opportunity-attack` | Reaksi |
| `POST /api/v1/campaigns/:id/encounters/:encounter_id/end` | Hasil |
| `POST /api/v1/campaigns/:id/npcs` | Kenalan |
| `GET /api/v1/campaigns/:id/npcs` | Kenalan |
| `GET /api/v1/campaigns/:id/npcs/:npc_id` | Kenalan |
| `PUT /api/v1/campaigns/:id/npcs/:npc_id` | Kenalan |
| `DELETE /api/v1/campaigns/:id/npcs/:npc_id` | Kenalan |
| `POST /api/v1/campaigns/:id/npcs/:npc_id/describe` | Kenalan |
| `POST /api/v1/campaigns/:id/threads` | Benang cerita |
| `GET /api/v1/campaigns/:id/threads` | Benang cerita |
| `GET /api/v1/campaigns/:id/threads/:thread_id` | Benang cerita |
| `POST /api/v1/campaigns/:id/threads/:thread_id/advance` | Benang cerita |
| `POST /api/v1/campaigns/:id/threads/:thread_id/resolve` | Benang cerita |
| `POST /api/v1/campaigns/:id/consequences` | Konsekuensi |
| `GET /api/v1/campaigns/:id/consequences` | Konsekuensi |
| `POST /api/v1/campaigns/:id/consequences/:consequence_id/settle` | Konsekuensi |
| `POST /api/v1/campaigns/:id/locations` | Lokasi |
| `GET /api/v1/campaigns/:id/locations` | Lokasi |
| `GET /api/v1/campaigns/:id/locations/:location_id` | Lokasi |
| `PUT /api/v1/campaigns/:id/locations/:location_id` | Lokasi |
| `GET /api/v1/campaigns/:id/scene` | Meja permainan, Lokasi |
| `POST /api/v1/campaigns/:id/arcs` | Bab |
| `GET /api/v1/campaigns/:id/arcs` | Bab |
| `GET /api/v1/campaigns/:id/arcs/:arc_id` | Bab |
| `POST /api/v1/campaigns/:id/arcs/:arc_id/advance` | Bab |
| `POST /api/v1/campaigns/:id/arcs/:arc_id/complete` | Bab |
| `POST /api/v1/campaigns/:id/story/review` | Tinjauan |
| `POST /api/v1/dice/roll` | Lemparan |
| `POST /api/v1/dice/d20` | Lemparan |
| `POST /api/v1/dice/damage` | Lemparan |
| `GET /api/v1/dice/probability` | Peluang |
| `POST /api/v1/dice/probability/check` | Peluang |
| `POST /api/v1/dice/probability/attack` | Peluang |
| `GET /health` | Koneksi |
