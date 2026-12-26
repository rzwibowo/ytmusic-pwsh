# ytplayer go

🌐 **Bahasa:** **Indonesia** · [English](README.en.md) · [Basa Jawa](README.jv.md)

Pemutar musik YouTube berbasis terminal dengan antarmuka interaktif, playback headless lewat VLC HTTP interface, SponsorBlock, lirik tersinkronisasi, dan tiga pilihan tema termasuk mode retro Walkman.

## Tampilan

### Cover Art ASCII & SponsorBlock (`Walkman Hitam`)
![Walkman Cover Art dan SponsorBlock](docs/screenshots/walkman-cover.png)

### Walkman Hitam & Lirik Tersinkronisasi (`t 2`)
![Walkman Hitam dan Lirik](docs/screenshots/walkman-hitam.png)

### Walkman Orange (`t 3`)
![Walkman Orange](docs/screenshots/walkman-orange.png)

### Original (`t 1`)
![Original](docs/screenshots/original.png)

## Fitur

- **Pencarian & Pemutaran**: cari lagu YouTube (`search`, `searchplay`, `searchqueue`), putar URL langsung (`playurl`), muat playlist YouTube, atau ambil playlist publik dari profil/channel.
- **SponsorBlock (`F3`)**: melewati segmen non-musik secara otomatis (`sponsor`, `intro`, `outro`, `selfpromo`, `interaction`, `preview`, `music_offtopic`, `filler`) lengkap dengan penanda `▒` pada progress bar.
- **3 Tema Tampilan (`F10`)**:
  - `1` — **Original**
  - `2` — **Walkman Hitam**
  - `3` — **Walkman Orange**
- **Playback Headless VLC**: kontrol via VLC HTTP interface dengan retry otomatis jika stream gagal di awal, preload lagu berikutnya, dan cache lokal otomatis.
- **Navigasi Playlist**: queue, **Repeat Playlist (`F4`)**, **Shuffle (`F7`)**, **YouTube Auto Recommendation (`F8`)** (berfungsi untuk hasil pencarian, playlist, maupun `playurl` YouTube), serta Local Playlist Manager.
- **Lirik & Cover Art**: lirik tersinkronisasi dari LRCLIB (`F6` / `lyrics`) dan cover thumbnail dalam mode **ASCII art** atau **block true-color** (`F9` / `thumbnail` / `thumb`).
- **Integrasi Windows**: mengirim metadata *Now Playing* (judul, artis, status, progress waktu) ke **Windows Media Controls (SMTC)** serta mendukung **global media keys** (`Play/Pause`, `Stop`, `Next`, `Prev`) meski jendela terminal tidak sedang fokus.
- **Autocomplete (`Tab`)**: melengkapi nama perintah dan alias di prompt.

## Shortcut Keyboard

| Tombol | Fungsi |
|---|---|
| `Space` | Play / Pause |
| `Left` / `Right` | Lagu sebelumnya / berikutnya |
| `Ctrl+Left` / `Ctrl+Right` | Mundur / Maju 10 detik |
| `Up` / `Down` | Tampilkan item playlist sebelum / sesudahnya |
| `F1` | Tampilkan bantuan |
| `F3` | Toggle SponsorBlock (`ON` / `OFF`) |
| `F4` | Toggle Repeat Playlist (`ON` / `OFF`) |
| `F5` | Tampilkan seluruh playlist |
| `F6` | Toggle Lirik Interaktif (`ON` / `OFF`) |
| `F7` | Toggle Shuffle (`ON` / `OFF`) |
| `F8` | Toggle Auto Recommendation (`ON` / `OFF`) |
| `F9` | Toggle Auto Thumbnail (`ON` / `OFF`) |
| `F10` | Siklus tema (`1: Original` -> `2: Walkman Hitam` -> `3: Walkman Orange`) |
| Media Keys | Global Play/Pause, Stop, Next Track, Previous Track |

## Perintah

| Perintah | Alias | Keterangan |
|---|---|---|
| `search <keyword>` | `s` | Cari lagu di YouTube |
| `searchplay <keyword>` | `sip` | Cari lalu langsung putar hasil pertama |
| `searchqueue <keyword>` | `siq` | Cari lalu langsung masukkan hasil pertama ke queue |
| `plays <number>` | `ps` | Putar lagu dari hasil pencarian |
| `queues <number>` | `qs` | Masukkan lagu hasil pencarian ke queue |
| `thumbs <number>` | `tbs` | Tampilkan thumbnail hasil pencarian |
| `playurl <url>` | `pu` | Putar URL YouTube atau media langsung |
| `play <number>` | `p` | Putar lagu dari playlist |
| `queue <number>` / `queue` | `q` | Tambah lagu ke queue / lihat isi queue |
| `pause` / `resume` / `stop` / `next` / `prev` | — | Kontrol playback |
| `playlist load <url>` | `plld` | Muat playlist YouTube dari URL |
| `playlist save` | `plsv` | Simpan playlist URL ke library lokal |
| `playlist show` | `plsh` | Tampilkan seluruh playlist aktif |
| `playlist manager` | `plmg` | Lihat daftar playlist lokal |
| `playlist use <n>` | `plus` | Pilih playlist lokal tanpa memutar |
| `playlist play <n>` | `plpy` | Pilih dan putar playlist lokal |
| `playlist delete <n>` | `pldl` | Hapus playlist lokal |
| `profile load <url\|@handle>` | `pfld` | Muat daftar playlist publik dari channel YouTube |
| `profile show` | `pfsh` | Tampilkan hasil playlist profil |
| `profile add <n\|all>` | `pfad` | Tambahkan playlist profil ke library lokal |
| `sponsorblock on\|off` | `sb` | Aktifkan/nonaktifkan SponsorBlock (`sb` saja untuk toggle) |
| `repeat on\|off` | — | Aktifkan/nonaktifkan Repeat Playlist |
| `shuffle on\|off` | — | Aktifkan/nonaktifkan Shuffle |
| `autorec on\|off` | — | Aktifkan/nonaktifkan Auto Recommendation |
| `theme <1\|2\|3>` | `t` | Ganti tema (`1` Original, `2` Walkman Hitam, `3` Walkman Orange) |
| `lyrics` | `ly` | Tampilkan lirik lagu |
| `thumbnail` / `thumb` | `tb` | Toggle auto cover thumbnail (sama seperti `F9`, atau pakai `on\|off`) |
| `thumb ascii\|block` | — | Ubah mode cover art antara ASCII art dan block |
| `now` | — | Tampilkan thumbnail dan lirik |
| `status` / `cache` / `help` / `quit` | — | Status playback, pemakaian cache, bantuan, keluar |

## Persyaratan

- Go 1.25+ (untuk build dari source)
- VLC media player
- `yt-dlp` dan Node.js (atau JS runtime lain yang didukung `yt-dlp`: `deno`, `node`, `bun`, `quickjs`)
- Koneksi internet (Windows untuk integrasi SMTC & global media keys)

## Setup

Jalankan:

```bat
setup.bat
```

Setup akan mendeteksi VLC dan Node.js, mengunduh `yt-dlp.exe`, membuat `config.json`, lalu membangun `ytplayer.exe`.

## Menjalankan

```bat
runplayer.bat
```

Atau langsung jalankan executable:

```powershell
.\ytplayer.exe
```

Override port HTTP VLC jika diperlukan:

```powershell
.\ytplayer.exe -http-port 9595
```

Konfigurasi lokal disimpan di `config.json` (sengaja di-ignore Git karena berisi path executable spesifik komputer), sedangkan state pemutar dan playlist tersimpan di folder `data/`.

## Build Manual

```powershell
$env:GOCACHE = "$PWD\.gocache"
go vet ./...
go build -o ytplayer.exe .
```

Versi PowerShell lama tetap tersedia di `playerv2.ps1` sebagai referensi.

## Penafian & Hak Cipta (Disclaimer)

- **Tidak Ada Afiliasi**: Proyek ini adalah proyek sumber terbuka independen dan **tidak berafiliasi, tidak disponsori, tidak didukung, maupun memiliki hubungan resmi** dengan **YouTube / Google LLC**, **Sony Corporation**, **SponsorBlock**, atau **LRCLIB**.
- **Merek Dagang & Hak Cipta**: **YouTube** adalah merek dagang dari Google LLC. **WALKMAN** adalah merek dagang terdaftar milik **Sony Corporation**. Seluruh merek dagang, hak cipta, dan hak kekayaan intelektual lainnya adalah milik masing-masing pemegang haknya dan sepenuhnya dihormati. Tema "Walkman" dalam aplikasi ini semata-mata merupakan penghormatan visual bertema retro dan bukan produk resmi Sony.
- **Penggunaan yang Sah & Anti-Pembajakan**: Aplikasi ini ditujukan hanya untuk pemutaran pribadi dan non-komersial atas konten yang tersedia secara publik atau konten yang Anda miliki hak/izinnya melalui perangkat lunak pihak ketiga (`yt-dlp` dan VLC). Proyek ini **tidak** meng-host, mendistribusikan ulang, menggandakan, atau memfasilitasi pembajakan media maupun pelanggaran hak cipta. Pengguna bertanggung jawab penuh untuk mematuhi hukum hak cipta yang berlaku serta Ketentuan Layanan (*Terms of Service*) dari masing-masing platform yang diakses.

