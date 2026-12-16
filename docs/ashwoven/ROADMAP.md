# Ashwoven · 04 / Roadmap implementasi
14 Desember 2026 · [Audit](AUDIT.md) · [GDD](GDD.md) · [Teknis](TECHNICAL.md)

**Posisi sekarang:** spesifikasi fondasi. Branch ini hanya berisi empat dokumen baru. Kandidat perbaikan backend terpisah dan belum digabung. Milestone pertama adalah satu sesi Menara Pasang yang dapat dilanjutkan setelah reload. Nomor berikut mengurutkan dependensi, bukan tanggal rilis.

## Tahapan dan kriteria selesai

| ID | Prioritas dan dependensi | Hasil | Bukti sebelum lanjut |
|---|---|---|---|
| F0 | P0 sekarang | Tinjau kandidat safety, uji replica set dan isolasi jalur operator. Tutup risiko reaksi terpisah. | Injeksi kegagalan sebelum dan sesudah tiap write. HP, reaksi, versi dan event konsisten. Ulang key tidak menggandakan hasil. |
| F1 | P0 paralel F0 | Web lokal dengan fixture Menara Pasang, token visual, ID/EN dan komponen dialog. | Draf, dua pilihan, Sera, Nara, Lyra, idle, dadu, klarifikasi, error dan reload dapat didemokan di HP serta desktop. |
| F2 | P0 setelah F0 | Identitas, akses per pemilik, proyeksi publik, kampanye dan sesi. | Dua akun tidak dapat membaca atau mengubah karakter, event dan save satu sama lain. Tidak ada token operator di bundle. |
| F3 | P0 setelah F1 dan F2 | Hubungkan satu campaign, satu preset, satu sesi dan satu encounter. | Jalankan skenario di bawah terhadap database uji dan stub AI. Bedakan fixture dari koneksi nyata. |
| F4 | P1 setelah F3 | Snapshot, autosave, manual save, restore dan migrasi. | Save lama dapat dibuka tanpa merusak asal. Hasil dadu, party, jam dan antrean pulih. |
| F5 | P1 setelah F3 | Builder lengkap, paket portrait, inventaris, rest, level dan combat. | Setiap kelas dan ras yang tersedia dapat dipilih sesuai aturan. Semua ekspresi dapat dipratinjau. Uji konsentrasi, reaksi dan biaya resource. |
| F6 | P1 setelah F4 dan F5 | Kalender, pengetahuan NPC, penolakan, rumor, hubungan, camp, keluarga dan rumah. | NPC tanpa saksi tidak langsung tahu. Satu milestone keluarga berjalan sekali. Tidak ada penuaan otomatis. |
| F7 | P2 setelah F6 | Simulasi lintas benua, berita, politik, usaha, pasar dan suksesi. | Uji perubahan kepemilikan, keseimbangan ledger dan kesetaraan time skip dengan seed tetap. |
| F8 | P2 setelah F6 dan F7 | Kontrak, dewa, ritual, ascension, warisan dan epilog. | Jiwa hancur tidak dapat dibangkitkan. Uji penerus, hak domain dan larangan transfer ganda. |
| F9 | Sebelum rilis publik | Hardening, pemulihan data, optimasi biaya dan aksesibilitas. | Uji restore terjadwal, anggaran terukur, profil perangkat lambat, kebocoran data nihil pada suite akses, rollback latihan berhasil. |

## Paket kerja pertama

1. **BE-01** · dnd-dev. Bekukan contoh response dari handler aktual untuk sukses, warning, klarifikasi dan konflik. Uji satu permintaan hilang respons dan dua aksi serentak. Jangan menggabungkan branch tanpa persetujuan.
2. **BE-02** · dnd-dev. Tambah tes kegagalan persistTarget → SaveEncounterState → logTurn. Rancang command reaksi atomis dan pastikan sesi kosong mengikuti kontrak yang berlaku.
3. **UX-01** · ashwoven-design. Gambarkan urutan idle → Sera → aksi Nara → jawaban Lyra → hasil → jurnal. Berikan layout 390/1320 px, navigasi keyboard dan keadaan error.
4. **ART-01** · ashwoven-assets. Pisahkan latar mercusuar, tiga tokoh, dadu, frame dan ikon. Buat manifest serta verifikasi ekspresi, alpha dan crop. Mulai dari preset. Jangan memakai screenshot sebagai kontrol.
5. **FE-01** · ashwoven-frontend. Bangun alur lokal dari fixture BE-01 dan UX-01. Uji double click, pindah campaign, koneksi terputus, teks panjang dan hasil animasi yang dilewati.
6. **QA-01** · lintas bidang. Rekam perintah, revisi, fixture, hasil, screenshot dan bukti reload. Simpan issue yang belum ditutup beserta syarat reproduksinya.

## Skenario penerimaan Menara Pasang

- Mulai dengan Nara dan Lyra, satu kunci, satu sesi aktif dan nol event baru. Pastikan keadaan tenang tidak menampilkan Sera.
- Ketik “berikan itu”. Stub meminta klarifikasi. Jumlah item, giliran dan event tetap.
- Periksa kunci memakai roll terkontrol. Animasi menunjukkan hasil server. Kirim ulang command identik setelah simulasi timeout. Tepat satu kejadian mekanis muncul.
- Paksa warning kompaksi. Jurnal tetap menunjukkan hasil. Beralih campaign ketika request lambat dan pastikan respons lama tidak bocor.
- Masuk encounter. Tolak giliran yang salah. Pulihkan state setelah kegagalan reaksi. Akhiri sesi, buka kembali kampanye, cocokkan HP, item dan event dengan database.

## Antrean visual berikutnya

Batch 5 mencakup 13 tampilan. F4 membutuhkan manajemen save. F5 membutuhkan upload ekspresi. F6 membutuhkan kehamilan dan keluarga. F7 membutuhkan peta benua, kerajaan, organisasi faksi, bisnis, reputasi politik dan berita. F8 membutuhkan ascension, agama, kontrak ilahi dan ritual resurrection. Setiap tiket membutuhkan state awal, aksi, hasil, penolakan, pemulihan dan tampilan sempit.

## Keputusan terbuka

Sebelum F4 tentukan cakupan permanensi jiwa lintas slot. Sebelum F6 tentukan milestone anak dan durasi kehamilan per lore. Sebelum F7 tentukan jumlah benua dan frekuensi simulasi. Sebelum F8 tentukan prasyarat ascension. Sebelum memakai provider berbayar tetapkan batas biaya per sesi berdasarkan pengukuran. Selama belum diputuskan gunakan fixture eksplisit. Jangan mengubah usulan menjadi aturan tetap tanpa konfirmasi.
