# Ashwoven · 02 / Game Design Document
14 Desember 2026 · [Audit](AUDIT.md) · [Teknis](TECHNICAL.md) · [Roadmap](ROADMAP.md)

## Janji kepada pemain

Peta awal sama untuk setiap petualang. Di satu save Nara menjadi ratu. Di save lain ia menikahi iblis dan mengelola pelabuhan. Pemain bisa mencoba tindakan apa pun lewat teks. Dunia menilai apa yang mungkin berdasarkan kemampuan, bukti, sumber daya dan kehendak tokoh lain. Konsekuensi bertahan saat permainan dimuat ulang. Single-player lebih dahulu, antarmuka Indonesia dan Inggris.

## Keputusan pemilik

| Bidang | Aturan desain |
|---|---|
| 1C · Dunia | Beberapa benua dengan tempat, sejarah, faksi dan tokoh awal yang ditulis sebelumnya. Penguasa, peristiwa, hubungan, konflik dan akhir dapat berubah. |
| 2C · Politik | Bangun faksi, cari dukungan dan kuasai wilayah. Bedakan gelar, legitimasi, kendali wilayah serta reputasi tiap kelompok. |
| 3C · Hubungan | Budaya dan preferensi individu menentukan bentuk hubungan. Karakter dewasa dapat menolak, menikah lintas asal termasuk dengan iblis, merencanakan keluarga, mengalami kehamilan dan memiliki anak. Persetujuan tetap diperlukan. |
| 4A · Usia | Tidak ada penuaan otomatis. Kalender dapat maju tanpa mengurangi statistik atau mengganti portrait dewasa. |
| 5C · Ekonomi | Pasokan dan permintaan memengaruhi harga. Pemain dapat mengelola usaha, aset dan perdagangan. |
| 6B · Companion | Anggota party punya pengetahuan, tujuan dan batas. Mereka bisa menolak dan menawarkan alternatif. Pengkhianatan otomatis tidak termasuk pilihan ini. |
| 7C · Simulasi | Lokasi aktif, wilayah sekitar dan dunia global bergerak pada tingkat detail berbeda. Waktu disederhanakan. |
| 8C · Ilahi | Interaksi langsung, perjanjian, berkah dan konsekuensi bagi dunia. |
| 9C · Progres | Pemain dapat mencapai keilahian. Katalog level 1–20 menjadi fondasi. Syarat kenaikan ilahi masih perlu diuji. |
| 10B · Simpan | Autosave dan save manual. Tampilkan waktu dunia, karakter, lokasi dan ringkasan sebelum memuat. |
| Jiwa | Kematian tubuh memungkinkan ritual resurrection. Kehancuran jiwa bersifat permanen. Legacy memungkinkan kelanjutan melalui penerus. |
| Visual | NPC pakai preset. MC memilih preset atau mengunggah seluruh delapan ekspresi. Golden Thread, ekspresi dinamis dan legacy disetujui. |

## Satu sesi di Menara Pasang

1. Pilih kampanye dan tokoh. Tampilkan ringkasan sesi terakhir, lokasi dan tujuan yang diketahui. Saat hening, tampilkan lanskap saja.
2. Sera menarasikan tiga bunyi lonceng. Pemain dapat memeriksa kunci, naik ke menara atau menulis tindakan lain. Saran berubah sesuai situasi.
3. Jika pemain mengetik “berikan itu”, tanyakan barang dan penerima. Pertahankan draf. Jangan menghabiskan giliran, waktu atau item untuk klarifikasi.
4. Jika Nara meminta Lyra memainkan lagu yang melanggar sumpah, Lyra boleh menolak dan menawarkan jalan lewat dermaga. Tampilkan alasannya sebatas pengetahuan Nara.
5. Untuk tindakan berisiko, tampilkan dadu, modifier, total, dan hasil yang diizinkan. Natural 20 dan 1 memiliki efek visual berbeda. Keputusan akhir mengikuti aturan tindakan. Animasi dapat dilewati.
6. Setelah hasil tersimpan, perbarui scene, jurnal dan waktu. Di camp, pemain dapat beristirahat, membicarakan kejadian dengan party atau membuat save manual.

## Contoh konsekuensi untuk pengujian

| Keputusan | Prasyarat dan perubahan | Bukti setelah reload |
|---|---|---|
| Klaim takhta | Periksa suksesi, kursi kosong dan pendukung. Klaim yang lemah dapat memicu sidang. Klaim sah mengganti penguasa dan wewenang. | Peta wilayah menampilkan penguasa yang konsisten. Faksi lawan tetap memiliki sikap sendiri. |
| Menikahi iblis | Pastikan kedua pihak dewasa, bersedia dan memenuhi ketentuan hubungan. Catat saksi dan perjanjian secara terpisah. | Saksi dapat menyebarkan kabar. Kota yang belum menerima informasi tetap bersikap seperti sebelumnya. |
| Mengabaikan blokade | Ketika waktu dunia melewati tenggat, jalur dagang terganggu dan stok menurun. | Pasar menunjukkan perubahan harga, berita menyebut sumber dan tanggal. Membuka ulang layar tidak mengulang dampak. |
| Menghidupkan rekan | Periksa kondisi jiwa, kesediaan, bahan dan pelaksana. Jiwa terikat memerlukan pembebasan. Jiwa hancur menutup jalur ritual. | Bahan terpakai sekali pada hasil valid. Tidak ada kebangkitan dari jiwa yang hancur. |
| Menjadi dewa | Contoh syarat berupa pengikut, peristiwa besar, domain dan ritual. Perjanjian memuat biaya, kewajiban dan akibat pelanggaran. | Hak memberi berkah mengikuti domain dan catatan perjanjian. |

## Sistem yang saling memengaruhi

- Karakter dibentuk dari ras, varian, kelas, latar, atribut, keahlian dan perlengkapan yang diizinkan. Tampilkan alasan pilihan terkunci, efek multiclass, slot dan konsentrasi. Keputusan bertarung memperhitungkan inisiatif, gerak, aksi, bonus, reaksi, kondisi dan stabilisasi.
- Usulan waktu: dialog ringan bebas biaya, perjalanan dan istirahat menampilkan perkiraan sebelum konfirmasi. Saat lompatan waktu, berhenti pada keputusan penting. Tidak ada kemajuan saat aplikasi tutup. Kehamilan dicatat dengan kalender dunia. Durasi antar-ras belum diputuskan.
- Usulan keluarga: anak tumbuh melalui milestone yang dipilih pemain. Karakter dewasa tetap pada tampilan terpilih. Contoh Mira dewasa mewarisi kompas Kael dan lentera Nara. Usia di ilustrasi silsilah merupakan contoh cerita, bukan timer wajib.
- Usulan permanensi: jiwa yang hancur terkunci dalam garis waktu itu. Memuat save lama membuat cabang terpisah. Keputusan apakah larangan berlaku ke seluruh slot masih terbuka. Beri konfirmasi sebelum tindakan permanen yang diketahui pemain.
- Usulan ekonomi: tampilkan harga final, stok, pajak, pendapatan bersih dan alasan perubahan. Satu transaksi mengubah saldo, stok dan jurnal bersamaan. Faksi pemilik pelabuhan dapat mengubah pajak lewat keputusan yang sah.

## Bahasa visual dan cakupan layar

Lukisan fantasi maritim, panel hijau zamrud gelap, garis emas antik, serif gading. Benang emas menghubungkan keluarga, berpendar saat naik tingkat dan terurai saat kehilangan. Teks tetap terbaca tanpa animasi. Prioritaskan pembicara aktif. MC, NPC serta party tampil saat berbicara. Sera hanya saat narasi DM. Jangan menggambar teks kontrol ke dalam latar produksi.

| Alur | Tampilan dan keadaan wajib |
|---|---|
| Masuk dan lanjut | Login, daftar, pilih kampanye, slot kosong, manual, otomatis, konflik, pengaturan bahasa dan gerakan |
| Pembuatan | Semua kelas dan ras dari katalog, subkelas, latar, preview portrait, validasi ekspresi, ringkasan statistik |
| Bermain | Scene, pilihan, teks bebas, speaker, klarifikasi, pending, hasil, pemulihan koneksi, jurnal, peta, berita |
| Pertarungan | Bestiari pengelola, peserta, giliran, target, dadu, mantra, kondisi, reaksi, ringkasan |
| Kehidupan | Kedai, perekrutan, camp, istirahat, kenangan, pernikahan, kehamilan, rumah, silsilah |
| Dunia | Peta benua, pemerintahan, diplomasi, reputasi, usaha, pasar, persediaan, perdagangan |
| Akhir | Ritual, kondisi jiwa, agama, kontrak, ascension, epilog dan penerus |

Setiap fitur baru perlu bukti visual desktop dan mobile, keadaan kosong, gagal, berhasil serta langkah kembali. Rujuk indeks route di audit untuk cakupan saat ini. Mockup merupakan target desain. Status implementasi dinilai lewat kode dan tes.
