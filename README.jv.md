# ytplayer go

🌐 **Basa:** [Indonesia](README.md) · [English](README.en.md) · **Basa Jawa (ꦧꦱꦗꦮ)**

> ꧋ꦱꦸꦒꦼꦁꦫꦮꦸꦃ꧈ꦩꦸꦱꦶꦏ꧀ꦤꦁꦠꦼꦂꦩꦶꦤꦭ꧀꧉ *(Sugeng rawuh, musik nang terminal!)*

Pemuter musik YouTube nang terminal kanggo sing seneng ngrungokake lagu tanpa kakehan bukak browser. Diputer meneng-menengan nganggo VLC headless, wis ana SponsorBlock ben ora kejegur intro dawa, lirik mlaku dhewe, karo telung tema klebu gaya HP Sony Ericsson Walkman jadul, lek!

## Penampakan

### Cover Art ASCII & SponsorBlock (`Walkman Hitam`)
![Walkman Cover Art lan SponsorBlock](docs/screenshots/walkman-cover.png)

### Walkman Hitam & Lirik Mlaku (`t 2`)
![Walkman Hitam lan Lirik](docs/screenshots/walkman-hitam.png)

### Walkman Orange (`t 3`)
![Walkman Orange](docs/screenshots/walkman-orange.png)

### Original (`t 1`)
![Original](docs/screenshots/original.png)

## Fitur Unggulan

- **Golek & Nyetel Lagu**: golek lagu YouTube (`search`, `searchplay`, `searchqueue`), nyetel link langsung (`playurl`), ngemot playlist YouTube, utawa nyomot playlist publik saka channel/profil.
- **SponsorBlock (`F3`)**: otomatis nglumpati bagean sing dudu musik (`sponsor`, `intro`, `outro`, `selfpromo`, `interaction`, `preview`, `music_offtopic`, `filler`) — dadi pas lagu lagi intro ngobrol suwi langsung mencolot nang lagune, plus ditandhani `▒` nang progress bar!
- **3 Tema Kece (`F10`)**:
  - `1` — **Original** (kalem standar terminal)
  - `2` — **Walkman Hitam** (ireng-oranye mbois)
  - `3` — **Walkman Orange** (oranye njreng koyo HP jadul)
- **VLC Headless Anti Ribet**: dikontrol liwat VLC HTTP interface, nek stream awal gagal/kepleset 403 langsung dicoba baleni otomatis, lagu sabanjure dipreload, lan ana cache lokal.
- **Ngatur Playlist**: ana queue, **Repeat Playlist (`F4`)**, **Shuffle (`F7`)**, **YouTube Auto Recommendation (`F8`)** (tetep mlaku senajan nyetel saka `playurl` YouTube), lan Local Playlist Manager.
- **Lirik & Gambar Cover**: lirik sinkronisasi saka LRCLIB (`F6` / `lyrics`) karo cover art wujud **ASCII art** utawa **blok warna true-color** (`F9` / `thumbnail` / `thumb`).
- **Nyambung Windows**: ngirim info *Now Playing* (judul, penyanyi, status, karo wektune) menyang **Windows Media Controls (SMTC)** lan isa dipencet nganggo **tombol media keyboard** (`Play/Pause`, `Stop`, `Next`, `Prev`) senajan terminale ketutup jendela liyo.
- **Autocomplete (`Tab`)**: males ngetik dawa? Pencet wae `Tab`, mengko dirampungake dhewe.

## Tombol Cepet (Shortcut)

| Tombol | Gunane |
|---|---|
| `Space` | Play / Pause |
| `Left` / `Right` | Balik lagu sakdurunge / Maju lagu sabanjure |
| `Ctrl+Left` / `Ctrl+Right` | Mundur / Maju 10 detik |
| `Up` / `Down` | Ndeleng daftar playlist nduwur / ngisore |
| `F1` | Nuduhake panduan bantuan |
| `F3` | Uripke / Pateni SponsorBlock (`ON` / `OFF`) |
| `F4` | Uripke / Pateni Repeat Playlist (`ON` / `OFF`) |
| `F5` | Nuduhake kabeh isi playlist |
| `F6` | Uripke / Pateni Lirik Interaktif (`ON` / `OFF`) |
| `F7` | Uripke / Pateni Shuffle (`ON` / `OFF`) |
| `F8` | Uripke / Pateni Auto Recommendation (`ON` / `OFF`) |
| `F9` | Uripke / Pateni Auto Thumbnail (`ON` / `OFF`) |
| `F10` | Gonta-ganti tema (`1: Original` -> `2: Walkman Hitam` -> `3: Walkman Orange`) |
| Media Keys | Global Play/Pause, Stop, Next Track, Previous Track |

## Daftar Perintah

| Perintah | Cekakan | Keterangan |
|---|---|---|
| `search <kata kunci>` | `s` | Golek lagu nang YouTube |
| `searchplay <kata kunci>` | `sip` | Golek terus langsung setel sing nomer 1 |
| `searchqueue <kata kunci>` | `siq` | Golek terus langsung lebokno antrean nomer 1 |
| `plays <nomer>` | `ps` | Setel lagu saka hasil pencarian |
| `queues <nomer>` | `qs` | Lebokno hasil pencarian nang antrean |
| `thumbs <nomer>` | `tbs` | Ndeleng gambar cover hasil pencarian |
| `playurl <url>` | `pu` | Setel link YouTube utawa media langsung |
| `play <nomer>` | `p` | Setel lagu saka playlist |
| `queue <nomer>` / `queue` | `q` | Tambah lagu nang antrean / deleng antrean |
| `pause` / `resume` / `stop` / `next` / `prev` | — | Kontrol puter lagu |
| `playlist load <url>` | `plld` | Muat playlist YouTube saka URL |
| `playlist save` | `plsv` | Simpen playlist URL menyang koleksi lokal |
| `playlist show` | `plsh` | Tuduhake kabeh isi playlist aktif |
| `playlist manager` | `plmg` | Deleng daftar playlist lokal |
| `playlist use <n>` | `plus` | Pilih playlist lokal tanpa langsung nyetel |
| `playlist play <n>` | `plpy` | Pilih lan langsung setel playlist lokal |
| `playlist delete <n>` | `pldl` | Hapus playlist lokal |
| `profile load <url\|@handle>` | `pfld` | Golek playlist publik saka channel YouTube |
| `profile show` | `pfsh` | Deleng hasil playlist profil |
| `profile add <n\|all>` | `pfad` | Simpen playlist profil menyang koleksi lokal |
| `sponsorblock on\|off` | `sb` | Uripke/pateni SponsorBlock (`sb` tok dinggo toggle) |
| `repeat on\|off` | — | Uripke/pateni Repeat Playlist |
| `shuffle on\|off` | — | Uripke/pateni Shuffle |
| `autorec on\|off` | — | Uripke/pateni Auto Recommendation |
| `theme <1\|2\|3>` | `t` | Ganti tema (`1` Original, `2` Walkman Hitam, `3` Walkman Orange) |
| `lyrics` | `ly` | Tuduhake lirik lagu |
| `thumbnail` / `thumb` | `tb` | Uripke/pateni auto gambar cover (padha karo `F9`, utawa nganggo `on\|off`) |
| `thumb ascii\|block` | — | Ganti gaya cover art antarane ASCII art karo blok warna |
| `now` | — | Tuduhake cover art karo lirik bebarengan |
| `status` / `cache` / `help` / `quit` | — | Cek status, isi cache, bantuan, metu saka aplikasi |

## Syarat

- Go 1.25+ (nek arep build dhewe saka source)
- VLC media player
- `yt-dlp` karo Node.js (utawa JS runtime liyane sing didhukung `yt-dlp`: `deno`, `node`, `bun`, `quickjs`)
- Kuota internet sing lancar (Windows kanggo SMTC & global media keys)

## Cara Pasang (Setup)

Cukup jalanke:

```bat
setup.bat
```

Skrip setup mengko nggoleki VLC karo Node.js nang komputermu, ngundhuh `yt-dlp.exe`, gawe `config.json`, terus mbangun `ytplayer.exe`.

## Cara Nglakokake

```bat
runplayer.bat
```

Utawa langsung wae jalanke:

```powershell
.\ytplayer.exe
```

Nek port HTTP VLC bentrok karo aplikasi liyo, isa diganti:

```powershell
.\ytplayer.exe -http-port 9595
```

Setelan lokal disimpen nang `config.json` (sengaja ora dilebokno Git mergo path program tiap PC beda-beda), dene state pemuter karo playlist kesimpen nang folder `data/`.

## Build Manual

```powershell
$env:GOCACHE = "$PWD\.gocache"
go vet ./...
go build -o ytplayer.exe .
```

Versi PowerShell lawas isih disimpen nang `playerv2.ps1` dinggo kenang-kenangan/referensi.

## Disclaimer & Hak Cipta

- **Ora Ana Afiliasi**: Proyek iki murni proyek open-source mandiri lan **ora nduweni hubungan resmi, ora disponsori, lan ora didukung** dening **YouTube / Google LLC**, **Sony Corporation**, **SponsorBlock**, utawa **LRCLIB**.
- **Merek Dagang & Hak Cipta**: **YouTube** iku merek dagang duweke Google LLC. **WALKMAN** iku merek dagang resmi duweke **Sony Corporation**. Kabeh merek dagang lan hak cipta tetep dadi duweke sing nduwe hak lan tetep diajeni (*all rights and copyrights of Walkman respected*). Tema "Walkman" nang kene mung wujud penghormatan visual nostalgia warna retro, dudu produk resmi saka Sony.
- **Kanggo Pribadi & Dudu Pembajakan**: Aplikasi iki digawe mung kanggo pemutaran pribadi lan non-komersial lewat piranti pihak ketelu (`yt-dlp` lan VLC). Proyek iki **ora** nyimpen, nyebarake maneh, ng-host, utawa ndhukung pembajakan lan pelanggaran hak cipta. Sing nganggo tanggung jawab dhewe manut aturan hak cipta lan *Terms of Service* saka layanan sing diakses.

