# Ashwoven · 03 / Technical Design Document
14 Desember 2026 · [Audit](AUDIT.md) · [GDD](GDD.md) · [Roadmap](ROADMAP.md)

## Batas layanan

Pertahankan Go, Gin dan MongoDB sebagai satu aplikasi modular. Acuan perilaku saat ini adalah audit dua revisi. Bagian bertanda target adalah rancangan untuk implementasi berikutnya.

```mermaid
flowchart LR
  UI[Web pemain] --> Gate[Gateway pemain]
  Gate --> Service[Use case Go]
  Service --> Rules[Aturan dan simulasi]
  Service --> AI[Adapter narasi]
  Service --> DB[(Mongo replica set)]
  Gate --> Media[Portrait privat]
```

Target gateway dapat berada di proses Go yang sama. Verifikasi sesi, kepemilikan campaign, save aktif dan relasi objek anak sebelum membaca maupun menulis. Pisahkan DTO pemain dengan daftar field yang diizinkan dari DTO pengelola. Proyeksikan hanya fakta yang diketahui pemain. Endpoint seed, review privat dan pengaturan provider tetap di sisi operator. Saring event lama juga. Gunakan sesi HttpOnly, Secure, SameSite dan perlindungan CSRF untuk mutasi berbasis cookie. Batasi origin, ukuran, frekuensi dan biaya. Rahasia operator serta provider hanya di server. Log sebatas ID korelasi, versi, jenis tindakan, durasi dan kode hasil.

## Kontrak yang dapat diuji

1. Baca GET /api/v1/campaigns, pilih campaign.id berupa hex Mongo. Di bawah /api/v1/campaigns/{id}, baca /characters, /sessions/active, /scene, /events/recent dan /encounters/active secara terpisah. Jangan menggunakan ID dokumen karakter sebagai pengganti character_id logis. Jika sesi belum aktif, tawarkan buat dan mulai hanya bila berwenang.
2. POST /api/v1/campaigns/{id}/actions membawa satu pesan. Pada kandidat gunakan Idempotency-Key UUID baru per niat. Simpan key, identitas scope dan fingerprint permintaan hingga status jelas. Kandidat membatasi input 4096. Validasi ulang handler sebelum membuat klien.
   
   ```json
   {"character_id":"nara","input":"Aku mendekatkan kunci ke lonceng."}
   ```
3. Respons JSON needs_clarification menampilkan clarification dan mempertahankan draf. Tidak ada event baru. Jawaban yang mengganti isi adalah perintah baru. Jika berhasil, konsumsi narration, event dan hasil mekanis yang benar-benar tersedia. Warning dapat berarti aksi sudah terjadi tetapi kompaksi gagal. Jangan kirim ulang.
4. Pada 409 atau koneksi terputus, hentikan submit, baca kembali sesi, status tokoh, encounter dan event. Cocokkan identitas tindakan bila tersedia. Jangan simpulkan rollback dari jurnal kosong. Jika status masih ambigu tampilkan pemulihan manual. Retry aksi identik hanya dengan key semula bila server mendukungnya. Jangan retry otomatis pada endpoint lainnya. Pada 401 pulihkan sesi, 429 beri jeda dan pertahankan draf.
5. Pisahkan aksi pemain, resolve-turn dan next-turn. Jangan majukan giliran dari klien hanya karena animasi selesai. Animasi memakai hasil server. UI kalkulator peluang tidak pernah menulis hasil ke permainan.

## Target konsistensi

Pada kandidat /actions, pembentukan narasi mendahului transaksi. CommitTurn memeriksa turn_version dan sesi aktif lalu menyimpan perubahan serta event. Pertahankan mekanisme itu sambil memperluas perlindungan ke reaksi dan command encounter. Jika narasi gagal sebelum commit, batalkan perubahan tertunda. Jika muncul kegagalan setelah commit, pulihkan dari hasil yang tersimpan. Biaya provider dapat tetap terjadi.

Target tambahan: gunakan receipt unik per (save_id, command_id) dengan hash isi dan hasil. Tolak key sama dengan isi berbeda. Pakai versi save dan versi encounter sebagai kondisi tulis. Tetapkan seed dan hasil roll sekali per operasi. Simpan efek, biaya, jadwal, receipt dan event di transaksi yang sama. Efek eksternal melalui outbox idempoten. Jangan panggil AI dalam closure transaksi yang dapat diulang. Sebelum fitur ini tersedia batasi pada satu instance privat.

## Target data dan migrasi

| Data usulan | Kunci dan isi | Invarian |
|---|---|---|
| world_templates | template_id, content_version, lokasi, faksi, sejarah awal | Bekukan versi per save. Perubahan pemain disimpan sebagai selisih. |
| saves, snapshots | owner_id, campaign_id, save_id, parent_revision, revision, schema_version, clock, RNG, hash | Snapshot manual tidak ditimpa autosave. Tandai siap hanya setelah semua bagian lolos verifikasi. |
| world_events | unik (save_id, seq), command_id, sebab, pelaku, visibility, perubahan terstruktur | Urutan monoton. Replay menerapkan fakta tanpa meminta AI atau melempar ulang. |
| scheduled_events | unik (save_id, effect_id), due_tick, scope, status | Indeks (save_id, status, due_tick). Efek yang sudah diterapkan tidak diproses ulang. |
| actors, bonds, knowledge | save_id, actor_id, pasangan ID berarah, fakta, sumber, waktu, soul_state | Ingatan perlu sumber. Rasa percaya A kepada B terpisah dari arah sebaliknya. |
| holdings, ledger | save_id, pemilik, wilayah, akun, mata uang, jumlah satuan terkecil, transaksi | Transfer seimbang. Perubahan stok dan saldo satu kesatuan. |
| portrait_packs | owner_id, pack_id, version, manifest, status | Paket siap bersifat immutable. Save merujuk versi tertentu. |

Migrasi bertahap: backup dan uji restore dulu. Tambah field opsional, inventaris ID ganda, tetapkan owner melalui pemetaan eksplisit dan karantina record tanpa pemilik. Buat snapshot awal dari kondisi aktual karena event lama tidak cukup untuk replay. Backfill berulang harus menghasilkan checksum sama. Baca bayangan dan bandingkan sebelum mengalihkan traffic. Jika berbeda, hentikan mutasi, ekspor event baru dan pulihkan checkpoint yang sudah diuji. Pertahankan pembaca skema lama sampai verifikasi selesai.

## Target simulasi dan AI

- Geser kalender hanya dari aktivitas sah. Ambil pekerjaan jatuh tempo dengan urutan (due_tick, priority, effect_id). Batasi per batch dan simpan cursor sebelum melanjutkan. Jangan menerima tindakan baru ketika catch-up belum selesai.
- Aktif menghitung tindakan dan respons NPC setempat. Regional mengagregasi stok, rumor dan pengaruh saat perjalanan atau rest. Global menghitung perubahan antarwilayah per periode. Satu kejadian punya satu pemilik simulasi agar pindah lokasi tidak menggandakan efek. Perbandingkan lompatan tujuh hari dengan tujuh langkah harian untuk seed dan keputusan yang sama.
- AI menerima ringkasan publik, fakta yang diketahui pembicara, ingatan relevan serta opsi sah. Usulan aksi asing harus masuk validasi prasyarat, harga, otoritas dan ruang lingkup. Jika mekanik belum ada, ajukan klarifikasi atau konsekuensi naratif terbatas. Jangan memberikan gelar atau aset hanya karena tertulis di prosa.
- Target dialog terstruktur memakai speaker_id, kind, expression dan text. Batasi speaker ke peserta scene. Gunakan neutral pada ekspresi tidak dikenal, sembunyikan portrait saat idle. Teks provider diperlakukan sebagai teks biasa.
- Gunakan stub dalam CI. Anggaran rolling hour di infrastructure/ai/budget.go menghitung panggilan. Ukur intent, narasi, ringkasan, retry dan cache terpisah. Estimasi per sesi = jumlah (token masuk × tarif masuk + token keluar × tarif keluar) / 1.000.000 bila tarif per sejuta. Simpan versi tarif dan pisahkan estimasi dari tagihan. Tarif, batas dan model final masih terbuka. Uji 30 aksi ID dan EN termasuk gangguan provider. Saat kuota habis tawarkan ringkasan mekanis jika fakta lengkap atau tahan aksi untuk dicoba lagi.

## Target web dan aset

Usulan awal web/ dengan Vite, React, TypeScript. Pisahkan api, features/play, features/character, features/saves dan ui. Query key mencakup pengguna, campaign dan save. Batalkan hasil scope lama saat berpindah. Simpan draft lokal terpisah. Mulai dengan komponen DOM dan CSS, muat renderer 3D secara malas serta berikan opsi tanpa gerakan.

Desktop memiliki scene, jurnal dan party yang dapat ditutup. Mobile memakai satu kolom, input di atas keyboard dan panel sementara. Uji fokus keyboard, layar 390 dan 1320 px, teks ID/EN panjang, kontras, reduced motion dan fallback portrait.

Paket MC wajib memuat neutral, happy, angry, sad, embarrassed, injured, affectionate, terrified. Manifest menyimpan versi, dimensi, anchor wajah, alpha, checksum dan provenance. NPC merujuk preset yang stabil per save. Unggah privat satu file per slot melalui jalur media tersendiri. Verifikasi pemilik, signature, decode, batas byte dan piksel, re-encode, hapus metadata, tolak file aktif. Jangan membuka batas body API game secara global. Aktifkan paket atomis setelah delapan slot valid. Pertahankan paket lama jika gagal. Pisahkan ilustrasi, bingkai, ikon, teks dan animasi.
