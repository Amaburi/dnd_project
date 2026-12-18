# Ashwoven · Menara Pasang 1.3.2

[Panduan beta Mac, uji provider dan pemulihan save](BETA.md)

Mode offline dengan fixture Indonesia dan Inggris. Tidak membutuhkan server game, akun, token atau biaya AI. Buka file HTML hasil build di Chrome atau Safari desktop. Jika browser memblokir penyimpanan file lokal, pakai server lokal dari folder yang sama melalui python3 -m http.server 4173 --bind 127.0.0.1 dan pertahankan alamat, port serta profil browser.

## Development

Node 24, npm ci, npm test, npm run dev. npm run build menjalankan typecheck dan membuat dist/index.html mandiri. Notices dependensi ada di notices/. Tes browser opsional dari root proyek memakai Python Playwright dengan Chromium setelah build, jalankan python tests/browser.py.

## Uji permainan

Pilih Petualangan baru, beri nama dan pilih kelas. Pilih wajah ras, preset statis kelas, atau delapan ekspresi kustom. Nama awal bisa diganti. Amati pantai untuk menguji idle. Ketik “tanya Lyra”, lalu “buka pintu”. Petunjuk memberi +3 saat membuka dan menurunkan DC lagu. Hadapi penjaga lewat lagu atau uraikan sihirnya. Jika tumbang, istirahat untuk kembali. Jika menang, ke kemah, bicara dengan Kael dan istirahat untuk epilog.

Buku membuka 100 catatan terakhir. Ikon simpan membuka satu slot manual serta autosave. Memuat salinan manual mengganti autosave. Data tersimpan di localStorage browser, terikat origin dan bisa hilang saat pindah file, memakai mode privat atau menghapus data situs. Jangan gunakan untuk kampanye utama.

## Batas tahap pertama

src/game.ts hanya mencocokkan kata kunci tindakan yang tersedia. Angka dan aturan adalah fixture, bukan simulasi Go. Saat terhubung kelak, gunakan adapter tepercaya dan hasil roll dari backend. Jangan taruh token operator di web. src/Die.tsx merender icosahedron dengan proyeksi ortografis, tanpa simulasi fisika. src/art/manifest.json mencatat dua latar dan atlas transparan untuk empat tokoh. Empat atlas baru memuat delapan ekspresi masing-masing. Ras dan latar memengaruhi profil saja. Subkelas hanya referensi. Perjalanan terbuka seusai epilog. Atribut masih contoh. Mode offline dan progres kampanye Go terpisah.

## Migrasi v0.1 dan v0.2

Gunakan profil browser dan origin yang sama. Untuk file lokal, tutup game lalu cadangkan HTML lama di tempat lain. Taruh versi baru dengan nama dan lokasi persis seperti file lama. Dukungan localStorage file lokal bergantung browser. Aplikasi mencoba slot versi sebelumnya jika slot v0.3 kosong. Begitu bisa melanjutkan, gunakan Simpan & muat untuk ekspor JSON. File HTML lama sendiri tidak memuat progres. Impor JSON hanya untuk satu slot dan mengganti autosave setelah konfirmasi.

## Menu pemain

Tekan HP untuk lembar karakter, ransel untuk ramuan, ikon orang untuk party dan wajah untuk galeri. Ramuan memulihkan maksimal 5 HP dan tidak menghidupkan karakter yang tumbang. Kelas menentukan spesialisasi demo dalam tiga kelompok. Katalog berasal dari model Go revisi 30aa271.

## Portrait dan transfer

Untuk pindah dari v0.2–0.8 gunakan Simpan & muat → Ekspor JSON di versi lama, lalu Impor JSON di versi baru. Simpan cadangan sebelum mengganti slot. JSON menyertakan gambar kustom, jadi jaga privasinya.

Unggah delapan PNG atau WebP, masing-masing maksimal 4.000.000 byte, tiap sisi 64–4096 piksel. Gambar diperkecil di browser hingga 384 piksel dan dikompresi. Pilih gambar lebih sederhana jika hasil kompresi masih terlalu besar. Untuk uji tambahan jalankan python tests/portraits.py setelah build.

## Jejak hidup 0.4

Setelah epilog, pilih Jejak hidup. Temani Kael di Aruna atau Lyra di Velis, kembali ke menara dan temui mereka di Aruna untuk menikah. Buka tab Keluarga untuk menunda, adopsi atau kehamilan. Kehamilan memasuki tahap kedua setelah 90 hari dan kelahiran setelah 270 hari kalender permainan. Desa dan relasi memakai cabang lokal tetap. Satu pasangan dan satu anak per save.

Di Namar, melintasi Tirai menyebabkan kematian setelah konfirmasi. Pilih ritual untuk pulang dengan 6 HP. Memutus benang mengunci perjalanan dalam save itu. Salinan lama masih bisa dimuat. Tumbang dalam pertempuran menara tetap bisa dipulihkan lewat istirahat.

## Takhta & sumpah 0.5

Pilih sumber Ras untuk 14 pasang wajah. Human perempuan memakai delapan ekspresi Nara. Versi 0.6 menambahkan ekspresi untuk 27 wajah lain. Sumber Kelas dan Unggah punya tampilan sendiri. Save lama tetap menggunakan portrait semula.

Setelah epilog buka Takhta & sumpah. Kirim gandum di Velis, pilih sumpah di Namar lalu putuskan pemerintahan di Aruna. Dukungan positif membuka pilihan masing-masing. Varos mengubah pemulihan ritual menjadi 4 HP, Ilya 8 HP. Keputusan, ingatan Kael atau Lyra dan kabar politik musiman berasal dari aturan lokal. Untuk mencoba cabang lain buat save manual sebelum memilih. Jalankan python tests/realm.py setelah build dengan Playwright Chromium untuk menguji pilihan wajah dan migrasi v0.4.

## Jelajah 0.6

Saat membuat karakter pilih Ras dan pratinjau ekspresi. Nara tetap Human perempuan. Atlas ilustrasi memiliki sedikit variasi proporsi dan ekspresi. Setelah epilog buka Jelajah untuk menemui empat NPC. Waktu perjalanan mengikuti jarak dan musim keberangkatan. Hadiah masuk ke Tas. Pilihan busana tampil sebagai ikon di lembar karakter dan memengaruhi cek lokal. Portrait tetap sama.

## Peta, pasar dan percakapan 1.3.2

Di permainan baru, buka Peta dan pilih pelabuhan. Legenda menandai posisi, tujuan, titipan dan rute. Periksa jam tiba sebelum memilih Berlayar. Di pelabuhan, pilih Sapa untuk menanyakan kisah, tujuan atau kenalan warga. Buka Pasar untuk menjual barang, mengobrol atau menawar. Kesempatan menawar tersedia sekali sehari. Jika diterima, potongan satu emas berlaku untuk satu pembelian di pelabuhan tersebut. Perjalanan dan perdagangan mengikuti slot lokal. Slot klasik membuka pelayaran setelah epilog.

Seratus warga tetap punya riwayat tersendiri dalam bahasa Indonesia dan Inggris. Pendatang memakai cerita berdasarkan pekerjaan. Percakapan pilihan bisa dimainkan tanpa koneksi AI.

## Kalender dan pelayaran 1.3.1

Jam menggunakan format 24 jam dan tanggal DD/MM/YYYY. Cerita baru dimulai pukul 08:00 pada 1 Maret 1248. Waktu hanya berjalan saat melakukan aksi. Buka jam di Jelajah atau peta pelayaran untuk menunggu 1 jam, 8 jam, 1 hari, 7 hari atau 30 hari. Dua pilihan terpanjang memerlukan konfirmasi. Menunggu tidak memulihkan HP.

Durasi dasar dari Menara Pasang ke Aruna, Velis dan Namar masing-masing 6, 12 dan 36 jam. Aruna–Velis 8 jam, Aruna–Namar 24 jam dan Velis–Namar 18 jam. Rute berlaku dua arah. Musim semi dimulai Maret, panas Juni, gugur September dan dingin Desember. Faktor durasi sesuai musim keberangkatan adalah 1, 0,875, 1,25 dan 1,5 dengan pembulatan ke atas per 15 menit. Papan tugas diperbarui setiap tengah malam. Titipan aktif tetap tersimpan. Bantuan kemah dan kabar politik mengikuti musim kalender.

Jam save menggabungkan waktu lokal dengan selisih menit dari aksi server yang sudah dikonfirmasi. Gerakan eksplorasi server memakan 60 menit, percakapan 10 menit, aksi pemain dalam combat 1 menit dan aksi lain 5 menit. Waktu perjalanan antarpelabuhan dan menunggu tersimpan di save lokal. Simulasi NPC, politik server dan tenggat berbasis giliran tetap memakai tick masing-masing. Memuat ulang browser tidak menghabiskan waktu. Untuk save lama, setiap kenaikan nomor musim lama dihitung sebagai satu hari sejak awal cerita.

## Prolog dan interaksi 1.3.0

Petualangan baru di launcher langsung menghubungkan tokoh ke campaign aktif setelah prolog. Tombol Kelola campaign tersedia untuk riwayat, pemulihan dan save lama. Membuat tokoh baru di campaign lama tetap memakai dunia dan rekan yang sudah direkrut di sana. Rombongan mengikuti data server. Galeri ekspresi menampilkan contoh tokoh, termasuk kenalan di luar rombongan.

Pilih Jelajah → Kedai → Berangkat untuk menemui Bram sebelum memasuki menara. Tanyakan risiko atau bayaran, tolak tawaran atau terima dan temui penerima. Isi titipan, tujuan, riwayat dan kepercayaan memengaruhi percakapan. Dialog pilihan serta kontrak memakai aturan lokal. Label kelas dan ras menjelaskan gaya bermain dan latar cerita, tanpa menambahkan bonus mekanis baru.

Input bebas memakai AI secara default di launcher. File HTML mandiri memakai aturan lokal. Bila server mengonfirmasi kegagalan interpretasi sebelum mekanik diproses di luar combat, permainan mencoba kata kunci lokal dan mempertahankan teks yang tidak dikenali. Hasil lokal tidak mengubah combat server. Bila respons hilang atau status aksi belum pasti, periksa riwayat sebelum mencoba lagi. Tidak ada pengiriman ulang otomatis.

## Kelola campaign di komputer sendiri

Gunakan Node 24, backend Go dari branch yang sama, dan MongoDB replica set untuk transaksi. Ikuti petunjuk root README untuk menyiapkan backend dan provider. Jalankan backend serta bridge pada mesin lokal tepercaya. Tetap gunakan loopback. Token operator memberi akses ke semua campaign dan hanya boleh berada di server atau proses bridge.

Dari web/ dengan DND_API_TOKEN yang sama di environment terminal, jalankan npm ci lalu npm run build. Untuk campaign baru jalankan npm run campaign sekali. Perintah ini membuat Menara Pasang, Nara, Lyra, pantai dan menara. Salin ID yang tercetak. Jika setup gagal di tengah jalan, periksa data yang sudah terbentuk sebelum menjalankan ulang. Untuk campaign yang sudah ada cukup gunakan ID dokumen MongoDB miliknya dan pastikan sudah ada karakter.

```sh
export ASH_CAMPAIGN='ganti_dengan_id_mongo_24_digit_heksadesimal'
export ASH_PORT=8080
export ASH_MAX_ACTIONS=50
npm run live
```

Buka http://127.0.0.1:4173 dan pilih Petualangan baru. Untuk save lama gunakan Kelola campaign. Coba “Aku menyapa Lyra dan menanyakan arti tiga dentang.” Lanjutkan dengan “Aku berjalan ke utara.” Respons bergantung pada model. Gunakan Cek riwayat untuk menyegarkan status. Mode offline tetap terpisah dan hanya mengirim ringkasan jika dipilih. Panel combat muncul setelah encounter disiapkan di backend.

Batas bridge menghitung percobaan aksi pemain dan monster per proses, termasuk retry. Mulai ulang mereset penghitung. Satu aksi dapat memicu beberapa panggilan provider. Biaya adalah estimasi dari pricing di configs/config.yaml. Gunakan batas provider untuk mengendalikan tagihan. Pengetesan otomatis memakai stub dan server HTTP simulasi tanpa tagihan.

Aksi pemain yang belum pasti disimpan di localStorage browser sampai dikonfirmasi atau dilupakan. Setelah reload status diperiksa tanpa mengirim ulang. Jika masih belum jelas, cek riwayat sebelum retry dengan ID sama. Server mencocokkan payload dan sesi pada event yang sudah tersimpan. Kehilangan respons sebelum commit, klarifikasi tanpa event, dan aksi monster tidak memiliki jaminan pemulihan yang sama. Tab lain dapat melihat progres lewat Cek riwayat.

## Pengujian integrasi

Dari root, jalankan tes berikut setelah build web. Gunakan MongoDB replica set khusus tes, Python Playwright dengan Chromium, Node 24 dan port 4173 kosong. CHROME opsional untuk executable lokal. Pengujian membuat database sementara.

```sh
ASH_WEB_TEST=1 MONGODB_TEST_URI='mongodb://127.0.0.1:27017/?replicaSet=rs0' go test -count=1 -race -tags=integration ./...
```

## Kontrak dan ingatan 0.7

Setelah epilog pilih Jelajah → Terima tugas → Temui. Kontrak ditentukan oleh hari, lokasi, kepercayaan dan politik saat diterima. Tujuannya tetap jika kamu berlayar ke tempat lain. Satu kontrak aktif per save. Untuk mengganti busana tutup dialog dan buka Tas. Tekan nama titipan di layar utama untuk kembali.

- Serahkan menggunakan d20 melawan DC 12. Bonus dasar +2, kepercayaan positif penerima menambah hingga +5, busana yang cocok +3. Berhasil memberi kedua NPC +1 dan 6 hingga 11 emas. Terlambat memberi 3 emas.
- Menjual memberi 14 emas. Pengirim kehilangan 2 kepercayaan, penerima kehilangan 1. Nilai kepercayaan dibatasi −5 sampai +5. NPC dengan nilai −2 atau lebih rendah menolak memberi tugas. Bayar 3 emas untuk memperbaiki satu poin di lokasi NPC itu. Ramuan berharga 5 emas dengan batas dua botol.
- Zirah kulit memberi +1 saat membuka pintu, zirah perak mengurangi balasan penjaga dari 3 ke 2 HP, jubah zamrud memberi +2 pada lagu dan jubah bintang memberi +2 untuk mengurai sihir. Hanya satu efek busana aktif.
- Kronik memuat 30 pengiriman terakhir. NPC mengingat pengiriman terakhir yang melibatkannya dalam rentang tersebut. Kepercayaan dan emas tetap ada meski catatan lama keluar dari riwayat.
- Kelola campaign dari layar permainan menyediakan Isi dari progres lokal. Periksa konteks sebelum mengirim. Ini menyertakan nama, situasi, lokasi, status keluarga, politik dan aktivitas kontrak tanpa foto. Aksi dikirim sebagai karakter server yang dipilih. Catat di Kronik menyalin hingga 1.600 karakter per respons, maksimum delapan respons. Teks itu ikut diekspor dalam save. Statistik server dan lokal tetap dikelola terpisah.

## Kitab Pasang 0.9

Buka Kitab Pasang di layar permainan untuk melihat 20 monster dan daftar mantra. Ujian baru tersedia setelah epilog Menara Pasang. Pilih wilayah lalu berlayar bila perlu. Periksa jam tiba sebelum berangkat. Simpan sebelum duel jika ingin mengulang dari kondisi semula. HP dan ramuan dibawa dari save lokal. Ketika duel berlangsung menu utama dan simpan tetap tersedia. Keluar melalui Mundur untuk membuka kembali tas dan peta. Mundur mempertahankan HP serta pemakaian ramuan, lalu monster pulih saat ditantang kembali.

- Percik menggunakan d20 dengan DC 11 dan memulihkan satu fokus. Gelombang membutuhkan dua fokus dan menghentikan regenerasi. Nyanyian menghabiskan tiga fokus dan menembus cangkang.
- Lindung menahan serangan, mengisi dua fokus dan membuat musuh melemah pada giliran berikutnya. Tidak bisa dipakai dua kali berurutan. Pulih menghabiskan dua fokus. Minum ramuan memakan satu giliran.
- Fokus mulai dari 3 dan maksimum 5. Kelas dengan spesialisasi kunci mendapat bonus Percik, pengurai sihir mendapat bonus Lindung, penyanyi mendapat bonus Nyanyian. Zirah kulit membantu Percik, zirah perak mengurangi balasan, jubah zamrud memperkuat Nyanyian dan jubah bintang memperkuat Gelombang.
- Setiap monster yang baru ditaklukkan menghasilkan 5 emas. Enam kemenangan pertama atas monster berbeda masing-masing memberi satu poin permanen. Tiga jalur masing-masing bisa ditingkatkan dua kali. Ada enam poin total, tanpa reset. Kekalahan mengembalikanmu dengan 6 HP dan tidak menghancurkan jiwa.
- Ujian memakai simulasi lokal dengan perilaku musuh berbasis kondisi. Hasil kemenangan dan tingkat penguasaan bisa disertakan dalam konteks Kelola campaign. Duel ini tidak mengubah data combat Go.

Uji dengan npm test, npm run build lalu python tests/trial.py dengan Playwright Chromium terpasang. Variabel CHROME opsional untuk path browser.

## Musim persiapan 0.9

Buka Kitab Pasang, pilih wilayah lalu pilih satu dari lima monster. ID 0–3 tetap sama dengan versi sebelumnya sehingga duel dan kemenangan lama tetap terbaca. Hadiah emas berlaku untuk kemenangan baru. Gunakan Lindung untuk melemahkan gerakan khusus berikutnya. Nyanyian menembus Cangkang, Gelombang menghentikan Mekar.

Sesudah epilog, Kronik menampilkan tujuan kontrak, politik dan ujian. Peta menandai penerima kontrak dan memperlihatkan kepercayaan lokal serta jumlah monster yang dikalahkan di tujuan pilihan. Lembar karakter menampilkan bonus tempur dan ekonomi.

Di Kemah & pasar, pilih satu pendamping untuk ujian berikutnya. Kael memperkuat Lindung sebesar satu poin, Lyra menambah satu fokus awal. Bonus terpakai saat masuk duel, termasuk jika kamu mundur. Kamu bisa memilih lagi setelah berganti musim. Makan satu bekal memulihkan 6 HP atau seluruh HP setelah membangun tenda. Bekal dibatasi lima dan ramuan dua. Pedagang menerima keduanya. Harga bekal lebih rendah di Velis, sedangkan harga tenda turun ketika kepercayaan lokal mencapai 2.

Fitur baru berjalan di save lokal. Jalankan python tests/market.py setelah build untuk memeriksa katalog, migrasi v0.8, jual beli, pendamping dan navigasi Kronik.

## 0.9.5

Semua 27 preset ras selain Nara menggunakan ilustrasi transparan hingga bahu. Masing-masing memiliki delapan ekspresi. Nara tetap menjadi Human perempuan. Bentuk wajah dan detail busana dapat sedikit bervariasi antarekspresi. Pemetaan atlas ada di src/portraits.ts. Jalankan python tests/gallery.py untuk melihat seluruh preset netral.

Build mandiri memakai WebP. Slot manual dan otomatis tetap memakai kunci penyimpanan versi 0.9. Browser bisa memisahkan penyimpanan lokal berdasarkan alamat atau nama file. Pertahankan salinan HTML lama dan gunakan alamat yang sama untuk mengakses save lama. Jalankan python tests/benchmark.py path/versi-lama.html dist/index.html untuk membandingkan median lima kali buka menu lokal.

## Jejak Dunia 1.1

Buka **Kelola campaign** lalu lihat **Jejak dunia**. Setiap campaign memiliki satu jam giliran, reputasi Warga, reputasi Penjaga dan daftar laporan. Semua karakter dalam campaign berbagi reputasi. Sesi baru melanjutkan keadaan tersebut. Save offline tetap terpisah.

Pada campaign baru, coba cari sesuatu di tangga batu atau bicara dengan Lyra. Hasil bergantung pada interpretasi model dan aturan server. Sebagai contoh, jika ancaman dikenali pada giliran 4, laporan jatuh tempo pada giliran 7. Membantu Lyra atau menepati janji kepadanya sampai akhir giliran 7 bisa mencegah laporan masuk. Membayar lebih saja tidak cukup. Jika laporan masuk, reputasi Penjaga berkurang 15. Laporan yang sudah masuk tidak dibatalkan secara retroaktif.

- Hanya aksi pemain yang berhasil dicatat memajukan waktu. Klarifikasi, penolakan, replay ID yang sama, reload, dan giliran monster tidak memajukan jam dunia.
- Perubahan sikap NPC yang tercatat memengaruhi Warga. Kedua reputasi dibatasi pada −100 sampai +100. Dampak interaksi ditentukan tabel NPC di server. Diperlukan NPC sungguhan dan hasil interaksi yang dikenal server. Model masih dapat salah menafsirkan tindakan.
- Insiden dengan dampak −15 atau lebih buruk membuka satu laporan per saksi. Insiden berulang tidak mengulur waktu. Perbaikan memerlukan dampak positif minimal 10 kepada saksi yang sama. Peningkatan sikap minimal 15 dapat memberikan dukungan Penjaga +5 sekali per NPC.
- Setiap 20 poin Warga atau 15 poin Penjaga menggeser DC Persuasion satu poin ke arah yang menguntungkan atau merugikan. Total pergeseran dibatasi ±3. Penemuan pertama objek atau jalur tersembunyi membuka akses arsip dan menurunkan DC Investigation 2 poin. Keduanya berlaku untuk uji skill biasa, bukan saving throw, serangan, atau pemeriksaan khusus kunci.
- Riwayat panel menampilkan 16 perubahan terakhir. Nomor panah merujuk giliran penyebab. Detail perubahan tetap melekat pada event MongoDB. Tidak ada panggilan AI tambahan untuk menghitung efek.
- Campaign lama mulai dari nol saat memakai versi ini. Riwayat lama tidak dihitung ulang. Setup campaign menambahkan objek tersembunyi pada campaign baru saja.

### Kontrak integrasi

GET /api/v1/campaigns/:id/world mengembalikan world dan difficulty. Klien mengirim tick terakhir saat POST actions. Server memeriksa receipt sebelum menolak tick kedaluwarsa dengan 409. Jika sesi atau giliran berubah, cek riwayat dan lupakan permintaan lama yang belum terkonfirmasi sebelum menyusun aksi baru. Jalankan backend dan web dari revisi yang sama.

WorldState.Advance menghitung efek berdasarkan interaksi yang berhasil diproses. CommitTurn menulis status dunia, perubahan NPC, versi campaign dan event dalam transaksi yang sama. Peristiwa buatan operator di luar jalur aksi pemain tidak menjalankan aturan ini. Pengujian otomatis memakai MongoDB replica set sementara, Chromium dan provider simulasi. Beta pemain dan perilaku NPC otonom berada di luar cakupan 1.1.

## Dewan Pelabuhan

Pada 1.1.1, buka Kelola campaign → Jejak dunia → Dewan Pelabuhan setelah aksi pertama berhasil dicatat. Campaign baru dari npm run campaign berisi tiga wakil. Untuk Menara Pasang versi lama, pastikan backend baru sudah aktif dan ASH_CAMPAIGN serta DND_API_TOKEN mengarah ke campaign yang benar. Di direktori web jalankan `npm run council` sekali. Perintah ini menambahkan wakil yang belum ada, mempertahankan Lyra lama dan berhenti jika nama sudah dipakai NPC lain. Hindari dua proses pemasangan bersamaan. Dewan mulai bekerja ketika minimal dua kursi terisi. Lakukan build ulang setelah memperbarui source.

| Wakil | Mandat | Dampak kebijakan |
|---|---|---|
| Lyra | Bantuan pangan | Kas −2, kelaparan −4, kerusuhan −1, DC Persuasion berkurang 1 |
| Ranu | Patroli | Kas −2, kerusuhan −4, kelaparan +1, DC Stealth bertambah 2 |
| Mira | Perdagangan | Kas +3, kerusuhan +2 dan pemasukan tambahan setiap giliran genap |

Sidang pertama berlangsung pada aksi keempat sejak dewan aktif. Sidang berikutnya setiap empat aksi tercatat. Minimal dua suara harus sepakat. Jika buntu, kebijakan lama berakhir dan kerusuhan naik. Wakil dengan mandat yang sesuai memimpin koalisi jika mendukung usul pemenang. Ketika kas kurang dari dua, hanya perdagangan yang bisa dibiayai. Wakil yang mati atau hilang tidak memberikan suara.

Coba “Aku membujuk dewan agar mendukung bantuan pangan.” Model mengklasifikasikan usul, lalu server memeriksa keberhasilan Persuasion. Petisi sukses terakhir memengaruhi penilaian wakil yang bersikap netral atau positif hingga sidang berikutnya. Permintaan pemain tidak menjamin keputusan. Pasangan fraksi yang sering sepakat makin percaya, sedangkan perbedaan pendapat mengurangi kepercayaan. Skor −3 hingga +3 ikut menentukan dukungan pada koalisi petahana.

Di antara sidang, seorang wakil bisa memakai kas untuk bantuan atau patroli, atau mencari pemasukan dengan risiko meningkatnya kerusuhan. Kelaparan dan kerusuhan masing-masing menambah DC Persuasion satu poin ketika mencapai 7. Batas akhir perubahan DC Persuasion tetap ±3.

Kabar interaksi penting dengan wakil dapat mengubah sikap satu rekan dewan. Kabar terakhir disimpan terpisah dari pengalaman langsung, sehingga mendengar kabar tidak dihitung sebagai pertemuan. NPC yang pernah ditemui dapat membela atau mengecam kelompok pada giliran berikutnya sesuai sikapnya. Pernyataan publik mengubah reputasi warga 5 poin dan tidak berulang selama sisi dukungannya sama.

Semua simulasi berjalan saat aksi pemain tercatat. Saat game ditutup tidak ada jam dinding, panggilan model tambahan, atau proses latar. Ini simulasi politik lokal dengan tiga mandat. Perang antarnegara, suksesi kerajaan dan jadwal harian individual belum tersedia.

## Uji provider dari macOS

Perintah ini dijalankan dari root repo dengan Go dan koneksi internet. MongoDB, browser, dan server game tidak diperlukan. Uji menggunakan input fiktif dan tidak mengirim data campaign. Key hanya dibaca dari environment. Hindari memasukkannya ke chat atau menyimpan key dalam source. Perintah berikut untuk zsh bawaan macOS memakai subshell agar key hilang setelah selesai.

```zsh
(
  read -rs 'GROQ_API_KEY?Groq API key: ' || exit 1
  echo
  export GROQ_API_KEY
  go run ./cmd/provider-check -live
)
```

Flag `-live` mengizinkan hingga dua permintaan berpotensi berbayar tanpa retry otomatis. Default mengikuti model Groq saat pengembangan, llama-3.3-70b-versatile. Jika sudah tidak tersedia, berikan `-model` dengan ID model yang mendukung Chat Completions dan keluaran JSON. Untuk provider lain gunakan `-provider openai -model ID_MODEL` dengan OPENAI_API_KEY atau `-provider deepseek -model ID_MODEL` dengan DEEPSEEK_API_KEY. Perintah ini tidak membaca file .env dan tidak mengubah provider server.

PASS berarti pemetaan aksi skill_check, persuasion, relief benar dan narasi kedua berisi teks. Total token mengikuti laporan provider. Ini pemeriksaan konektivitas dan kontrak dasar. Kualitas prosa, kemampuan mengingat lintas sesi dan biaya aktual memerlukan evaluasi terpisah. Tanpa flag live program berhenti sebelum mengirim permintaan.

## Penduduk Menara Pasang · 1.1.2

Jalankan build dari checkout repo lengkap. Direktori di Kelola campaign membaca profil publik dari internal/cast/public.json. Detail cerita masih dalam bahasa Indonesia. Saat offline, gunakan pencarian, filter kelompok, tautan relasi, dan pratinjau delapan ekspresi. Beberapa tokoh berbagi atlas wajah. Kelompok Rekan menandai calon pendamping, tanpa otomatis mengubah anggota party.

Campaign lokal baru mendapat 100 NPC melalui npm run campaign. Untuk campaign lama, jalankan server yang sudah diperbarui, lalu dari web dengan DND_API_TOKEN dan ASH_CAMPAIGN yang sesuai jalankan `npm run cast`. Impor melewati nama dan kursi dewan yang sudah terisi, termasuk NPC mati. Periksa jumlah yang ditambahkan. NPC kustom yang bentrok tetap dipertahankan dan profil presetnya bisa tidak tersedia.

Mulai sesi server, buka Penduduk, cari Tika dan pilih Siapkan dialog. Tinjau teks sebelum mengirim. Direktori dapat menghubungi seluruh preset hidup selama sesi aktif tanpa batas jarak. Parser memprioritaskan nama yang disebut dan menerima maksimal 12 nama. Rahasia muncul mulai tiga pertemuan dan sikap +25. Data rahasia disimpan di source server sehingga siapa pun yang membuka repo dapat membaca spoiler.

## Living NPC & Companion · 1.1.3

Di sesi AI lokal, pilih Penduduk → Rekan, kosongkan draf lalu pilih Ajak bergabung. Kirim perintah yang disiapkan. Perintah `/ajak Neris` dan `/pisah Neris` memakai satu giliran server tanpa panggilan model, dan tetap dihitung dalam kuota aksi bridge. Pengiriman saat pertarungan ditolak. Rombongan ini menemani cerita dan memengaruhi hubungan. Anggotanya belum menjalankan aksi tempur atau mengubah party offline.

Maksimal tiga rekan. Sikap minimum 5, 15 atau 25 tergantung sifat. Persahabatan dengan anggota aktif mengurangi syarat 5, rivalitas menaikkannya 10. Perhatian yang timpang dapat memicu kecemburuan. Jika sikap rekan menjadi negatif saat diserang, dikhianati lewat janji yang dilanggar atau kehilangan sekutu akibat pemain, ia membocorkan rute, meninggalkan party secara permanen dan reputasi penjaga turun hingga 5 poin. Hasil interaksi biasa masih bergantung pada klasifikasi provider.

Panel Rombongan & kabar menampilkan delapan kabar terakhir. Setiap tiga giliran, dua NPC di luar party dapat bekerja sama atau berselisih. Setiap enam giliran, satu pendatang dapat muncul hingga 12 per campaign. Reputasi menentukan profesinya. Waktu berjalan hanya saat aksi berhasil disimpan. Kampanye lama tanpa preset perlu menjalankan npm run cast. Data party disimpan bersama dunia campaign single-player.

## Companion Intelligence & Combat · 1.1.4

Buka Kelola campaign → Rombongan & kabar setelah merekrut rekan. Rekan dari save 1.1.3 memperoleh perlengkapan awal saat giliran berikutnya tersimpan. Profil dan tas disimpan saat berpisah. Setiap rekan memiliki senjata tetap, AC, HP, satu keahlian, satu ramuan dan perban (empat untuk perawat, satu untuk lainnya). Perlengkapan belum bisa dipertukarkan.

Kosongkan draf di luar pertarungan. Pilih taktik lalu kirim aksi. Perintah memakai satu giliran. Contoh perintah yang bisa diketik langsung

- `/perintah Neris auto` mengembalikan keputusan mandiri.
- `/perintah Neris jaga` menjaga barisan dengan tambahan 3 AC dan menarik serangan balasan.
- `/perintah Neris habisi` memberi tambahan 3 pada serangan terhadap target dengan HP setengah atau kurang. Rekan yang menolak menghabisi lawan mempertahankan taktik lama.
- `/rawat Neris` memakai satu ramuan untuk memulihkan hingga 10 HP.
- `/ritual Neris` memanggil jiwa yang masih utuh. Rekan bangkit dengan 6 HP dan harus diajak lagi.

Dalam encounter aktif yang disiapkan di backend, serangan, mantra atau aksi tempur pada giliran pemain memicu bantuan grup sekali per ronde. Rekan memakai inisiatif pemain. Mereka memilih target musuh dengan HP terendah, memakai perban bila terluka atau berlindung saat kritis. Monster yang masih bisa bertindak mendapat maksimal satu serangan balasan terhadap grup dengan statistik serangan dari statblock. Mekanisme ini terpisah dari giliran monster biasa dan dari duel offline.

Pada 0 HP rekan gugur. Jika pukulan terakhir berupa kerusakan nekrotik sebesar HP maksimum atau lebih setelah mitigasi, jiwa hancur dan ritual tidak tersedia. Rekan dapat memulai dialog ketika terluka atau tiap empat giliran aktif. Klik Balas lalu tulis jawaban. Enam kenangan penting terakhir tiap tokoh dapat dibaca di profil dan disertakan pada dialognya.

## Companion Intelligence & Combat · 1.1.5

Versi ini mengganti bantuan per ronde untuk encounter server yang baru menggulir initiative. Encounter lama tanpa slot rekan tetap memakai aturan 1.1.4 sampai berakhir. Duel offline tetap tersendiri. Persiapkan encounter di backend dengan karakter pemain dan monster, lalu buka Kelola campaign → Gulir inisiatif. Rekan aktif ikut d20 secara otomatis dan dapat diserang monster pada gilirannya. Angka di samping nama adalah total initiative.

Giliran rekan berjalan otomatis setelah 1,3 detik saat panel Kelola campaign terbuka. Matikan centang untuk memprosesnya satu per satu. Giliran pemain dan monster tetap memakai tombol masing-masing. Jika koneksi putus, cek riwayat dan urutan giliran sebelum mencoba lagi. Setiap resolusi otomatis memakai satu jatah aksi bridge.

### Keputusan rekan

Server memberi skor untuk menyerang, berjaga dan merawat berdasarkan kondisi, peran, sifat, taktik serta perbekalan. Jaga sekarang mengutamakan Dodge pada giliran sendiri. Pemilihan target serangan dapat memakai model yang dikonfigurasi di backend. Untuk mengaktifkan, jalankan server Go dengan variabel lingkungan `ASH_COMPANION_AI=1`. Default nonaktif. Hanya kandidat dalam selisih lima poin dari skor serangan tertinggi yang dipertimbangkan ketika setidaknya dua kandidat tersedia. Pilihan di luar daftar, kesalahan dan timeout enam detik memakai target lokal. Permintaan provider dapat dikenakan biaya walaupun waktunya habis.

### Perlengkapan

Di luar combat, buka Rombongan & kabar dengan kolom aksi kosong. Rekrut dua rekan lalu buka baris Tukar / beri ke pada kartu pengirim. Periksa dan kirim perintah. Setiap pertukaran memakai satu giliran. Contoh

- `/tukar Neris Suri senjata` menukar senjata utama. Kecocokan spesialisasi memberi +2 serangan. Torik mempertahankan palu pusakanya.
- `/tukar Neris Suri zirah` menukar zirah dan AC dasar.
- `/tukar Neris Suri pendamping` menukar perlengkapan tangan kiri. Kait membantu akurasi, tameng memberi AC, mortar memperkuat perawatan, pisau meningkatkan dadu kerusakan senjata ringan.
- `/tukar Neris Suri aksesori` menukar aksesori. Kompas memberi +2 initiative, taring +1 serangan, mutiara +1 pemulihan dan jangkar +1 AC.
- `/beri Neris Suri Emas` memindahkan satu emas. Perban dan Ramuan juga bisa diberikan satu per satu.
- `/hadiah Suri` memakai satu potion_of_healing biasa dari inventaris pemain aktif bila tersedia. Senjata dan zirah hanya dapat dipertukarkan antarrekan.

Setiap kit awal memperoleh lima emas. Kit lama dilengkapi saat giliran berikutnya tersimpan tanpa mengisi ulang ramuan atau perban.

## Bentrokan dinamis dan otonomi rekan · 1.1.6

Berlaku untuk Kelola campaign di campaign yang dibuat dengan npm run campaign (created_by bernilai ashwoven-local). Gunakan backend dan web versi yang sama. Tidak perlu membuat encounter manual. Campaign baru membekali Nara dengan rapier. Karakter lama tanpa senjata dapat menyerang dengan tangan kosong.

1. Mulai sesi. Ketik "Aku menyerang pengawal kerajaan" atau pilih Mulai bentrokan → Pengawal Kerajaan → Kirim aksi. Panel menawarkan 12 jenis monster katalog dan satu jenis pengawal. Teks bebas menggunakan parser provider. Nama musuh harus dikenali. Melihat lawan saja tidak memicu pertarungan bila parser mengklasifikasikannya sebagai pengamatan.
2. Deklarasi pertama membuat encounter dan menggulir inisiatif tanpa damage. Rekan aktif ikut serta. Saat giliran pemain, pilih Serang untuk menyiapkan perintah lalu kirim. Perintah eksplisit seperti `/serang Goblin` memakai resolusi lokal. Akhiri giliran untuk meneruskan urutan dan menetapkan kemenangan. Proses giliran monster melalui tombol seperti biasa.
3. Pilih Mundur atau kirim `/mundur` ketika bisa bergerak dan masih memiliki aksi. Mundur tidak menghasilkan jarahan. HP musuh yang bertahan tersimpan di campaign. Identitas lawan belum dibedakan per lokasi.
4. Menyerang pengawal mengurangi reputasi penjaga 20 dan warga 5. Mundur dari pengawal mengurangi reputasi penjaga lagi sebesar 5. Mulai reputasi penjaga −20, patroli turut membela pengawal dalam bentrokan berikutnya.

Setelah menang dengan rekan yang masih hidup, peti kelompok mendapat enam emas. Pilih Bagi jarahan atau kirim `/bagi` untuk membagi rata kepada anggota aktif. Sisa pembagian tetap di peti. Setiap kelipatan dua giliran di luar combat, satu rekan dapat membeli perban, ramuan atau peningkatan zirah dari emasnya sendiri. Setiap kelipatan tiga giliran, dua tokoh dapat bercakap atau berselisih. Kedekatan minimal 40 dapat memicu pasangan dewasa eksklusif. Sistem ini terpisah dari relasi pemain di mode offline.

Rekan yang keberatan dua kali atas serangan terhadap pengawal pergi ketika ada giliran berikutnya di luar combat. Mereka dapat kembali ke kemah setelah empat giliran jika reputasi penjaga pulih ke nol atau lebih. Ajak ulang untuk memasukkan mereka ke party. Pengkhianatan permanen tetap terpisah. Aktivitas ini memakai aturan lokal dan berjalan saat giliran disimpan.

## Melanjutkan petualangan · 1.1.7

Buka save lokal, pilih Kelola campaign lalu Hubungkan di luar pertarungan. Nama, ras, varian, latar belakang dan kelas menentukan identitas dalam campaign. Kombinasi yang sama membuka karakter server yang sama. Karakter baru memakai preset level 3 dengan subkelas pertama dan belati. HP, inventaris dan hasil tempur server terpisah dari save lokal. Pilih ringkasan untuk menyertakan konteks lokal.

Browser memeriksa status aksi tertunda saat sesi dibuka kembali pada alamat dan profil yang sama. Jika giliran atau encounter berubah, cek riwayat sebelum melupakan aksi. Menghapus data situs juga menghapus tautan dan aksi tertunda. Save lokal menyimpan satu cadangan per slot jika ruang cukup dan mencoba membacanya ketika data utama rusak.

Perintah rekan dan aksi tempur dinamis yang ditangani langsung melewati pembacaan riwayat AI. Target riwayat Ashwoven maksimal 800 token sebelum mempertahankan kejadian terbaru. Biaya aktual bergantung pada provider dan isi prompt lengkap.
