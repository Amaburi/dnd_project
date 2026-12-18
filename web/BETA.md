# Ashwoven 1.3.0 · Beta lokal di Mac

Gunakan salinan tepercaya dari repo lengkap dengan Node 24, npm, Go 1.21 atau lebih baru dan MongoDB replica set untuk transaksi. Gunakan database khusus beta. Jalankan dari direktori utama proyek, satu launcher saja. Pastikan port 8080 dan 4173 kosong. Jika memakai Terminal dari Finder, ketik `cd `, seret folder proyek ke Terminal lalu tekan Return.

## Instalasi

```sh
node web/mac.mjs install
open -e ~/.ashwoven/beta.env
```

Instalasi mengunduh dependensi, menjalankan tes web dan membangun aplikasi. Saat memperbarui versi, jalankan install lagi. File konfigurasi lama tetap dipakai. Isi MONGODB_URI dan GROQ_API_KEY lalu simpan. Biarkan DND_API_TOKEN yang dihasilkan otomatis. Simpan semua kredensial di luar repo. Untuk instalasi MongoDB lokal dengan replica set rs0 yang sudah aktif, URI dapat berupa `mongodb://127.0.0.1:27017/?replicaSet=rs0`.

## Verifikasi provider

```sh
node web/mac.mjs provider
```

Perintah opsional ini mengizinkan hingga dua permintaan berbayar Groq menggunakan data fiktif. Periksa hasil PASS, model dan jumlah token. Jika gagal, cek akses model di akun provider. Launcher dan tes memakai AI_MODEL dari beta.env, lalu environment terminal, lalu openai/gpt-oss-120b. Untuk menguji alternatif, pilih openai/gpt-oss-20b. Keduanya memakai JSON Schema ketat untuk aksi dan taktik. Estimasi biaya menggunakan tarif input biasa dan output tanpa diskon cache.

## Main

```sh
node web/mac.mjs new
```

Buka [Ashwoven lokal](http://127.0.0.1:4173) setelah alamat muncul. Gunakan Ctrl+C untuk berhenti. Untuk membuka campaign yang sama jalankan perintah berikut.

```sh
node web/mac.mjs play
```

Jika campaign sudah ada sebelum instalasi, simpan ID MongoDB campaign 24 digit heksadesimal milikmu dalam ~/.ashwoven/campaign.id dan gunakan play. Jika setup berhenti di tengah, periksa ID dan data yang sudah dibuat sebelum mencoba kembali. Hindari menimpa ID atau membuat duplikat.

## Skenario beta

1. Buka Petualangan baru di alamat lokal launcher. Baca profil kelas dan ras, lalu ikuti prolog. Sesudah itu karakter otomatis terhubung ke campaign dan kolom Tindakan bebas langsung tersedia. Save lama tetap menggunakan Kelola campaign. Karakter server baru memakai preset level 3 dengan subkelas pertama. Karakter dengan identitas sama memakai progres server sebelumnya.
2. Buka Detail karakter dan konteks untuk menyesuaikan konteks. Tanpa isian, permainan baru menyertakan identitas, adegan dan titipan dalam permintaan AI. Coba percakapan, rekrut companion dan mulai bentrokan. Cek riwayat setelah koneksi terputus. Hindari mengirim ulang aksi yang sudah tercatat.
3. Pilih Jelajahi kisah lokal untuk melihat Catatan sesi AI. HP, tas, lokasi dan party terakhir berasal dari server. Buka kembali panel untuk menyegarkan. HP, barang, ekonomi dan cerita lokal tetap terpisah. Save browser tidak dapat mengubah hasil combat atau memutar balik dunia MongoDB.
4. Di Rombongan, peta & catatan buka Cadangan & biaya sesi → Periksa cadangan komputer → Simpan ke komputer. Ada satu slot per campaign di ~/.ashwoven/beta/. Salinan JSON ini mencakup potret kustom dan jurnal lokal. Perlakukan sebagai data pribadi. Pulihkan autosave dari panel yang sama di menu utama. Simpan manual dulu jika ingin mempertahankan autosave saat ini. Cadangan ini tidak mencakup database, aksi tertunda atau kunci provider.
5. Cek jumlah token dan estimasi biaya saat bermain. Penghitung berlaku selama proses bridge aktif. Hanya respons yang melaporkan penggunaan yang terhitung. Biaya yang tidak dilaporkan, permintaan gagal dan panggilan tambahan bisa membuat tagihan berbeda. Verifikasi harga di configs/config.yaml dan gunakan batas pengeluaran provider. Batas bawaan bridge 50 percobaan, dapat diubah melalui ASH_MAX_ACTIONS.
6. Catat langkah, ukuran layar, giliran, hasil yang diharapkan dan hasil aktual saat melaporkan masalah. Jangan sertakan kredensial atau isi file konfigurasi.

## Pengujian pengembang

Dari root jalankan `go test ./internal/cast -run TestBetaLongCampaign -count=1` untuk 1.000 giliran dengan pemuatan ulang setiap 25 giliran. Simulasi ini menguji model dunia dan companion secara lokal. Untuk tes MongoDB dan browser lengkap lihat README web. Jalankan `python tests/controls.py` dari web setelah build untuk audit kontrol navigasi utama dan `python tests/benchmark.py dist/index.html` untuk lima pengukuran waktu buka lokal.

## Pembaruan dari 1.2.0

Jalankan ulang `node web/mac.mjs install` untuk memperbarui server lokal. File beta.env yang sudah ada tetap dipertahankan. Untuk campaign baru ketika database lama mengalami IndexKeySpecsConflict, tambahkan dua baris berikut ke ~/.ashwoven/beta.env dan pastikan akun MongoDB berhak membuat database tersebut.

```dotenv
AI_MODEL=openai/gpt-oss-120b
MONGODB_DATABASE=ashwoven_beta_120
```

Jika melanjutkan campaign lama, pilih nama database tempat campaign itu disimpan. Mengubah nama database tidak memindahkan data atau mengubah indeks lama. Gunakan `node web/mac.mjs provider` sebelum `new` atau `play`. Kegagalan HTTP 400 saat pembuatan JSON terjadi di provider sebelum respons masuk ke parser lokal.
