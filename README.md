# 📚 Military References Documentation

👋 **Welcome, and we’re really glad you’re here!**

Maybe you love history. Maybe you’re restoring an old vehicle, building a scale model, writing a book, or you’re simply curious about how complicated machines work. Whatever brought you, this project helps you build **your own offline library of technical manuals** from [military-references.com](https://www.military-references.com/).

The idea is simple: run one command, let it work, and find the PDFs neatly collected in one folder. ☕

> 💡 **Good to know:** this repository contains the _tools_, not the manuals. The documents are downloaded to your own computer when you run the program.

---

## 🧭 Table of contents

1. [What is this project?](#-what-is-this-project)
2. [What’s covered](#️-whats-covered)
3. [Why these documents are worth keeping](#-why-these-documents-are-worth-keeping)
4. [Who will enjoy this](#-who-will-enjoy-this)
5. [Quick start](#-quick-start)
6. [How the downloader works](#️-how-the-downloader-works)
7. [Understanding file names](#-understanding-file-names)
8. [Reading the logs](#-reading-the-logs)
9. [Syncing with Git](#️-syncing-with-git)
10. [Organising your library](#️-organising-your-library)
11. [Reader’s glossary](#-readers-glossary)
12. [Troubleshooting](#-troubleshooting)
13. [Frequently asked questions](#-frequently-asked-questions)
14. [Security](#-security)
15. [Responsible use](#️-responsible-use)
16. [Contributing](#-contributing)

---

## 🎯 What is this project?

It’s a small, focused toolkit with two parts:

| File            | What it does                                                             |
| --------------- | ------------------------------------------------------------------------ |
| 🐹 `main.go`    | Finds PDF links on eight category pages and downloads them into `PDFs/`  |
| 🐚 `upload.sh`  | Optionally validates, compresses, commits and pushes your files with Git |
| ⚖️ `LICENSE`    | The MIT License for the project’s code                                   |
| 🙈 `.gitignore` | Keeps build outputs and editor files out of Git                          |

The downloader uses only Go’s standard library, so there are no third-party packages to install. Every setting it needs is written near the top of `main.go`, where you can read it and change it.

---

## 🗂️ What’s covered

The downloader visits these eight sections of the source website.

### 🛡️ Tanks

[Browse the tank section](https://www.military-references.com/books/tanks-technical-manuals/). Material about tanks and related systems, such as tank guns. These documents are a window into how armour, firepower and mobility were balanced by different designers.

### 🚙 Infantry fighting vehicles (IFV/BMP)

[Browse the IFV section](https://www.military-references.com/books/ifv-bmp-technical-manuals/). Vehicles designed to carry infantry and support them. Interesting reading if you want to see how designers fitted people, equipment and protection into limited space.

### 🎯 Self-propelled guns (SPG/GMC)

[Browse the SPG section](https://www.military-references.com/books/spg-gmc-technical-manuals/). Artillery and gun carriages that move under their own power. GMC stands for _Gun Motor Carriage_, a term you’ll meet in American material.

### 🚀 Multiple launch rocket systems (MLRS)

[Browse the MLRS section](https://www.military-references.com/books/mlrs-technical-manuals/). Documentation about rocket launcher systems and the vehicles that carry them.

### 🛞 Armoured wheeled vehicles

[Browse the wheeled vehicle section](https://www.military-references.com/books/armored-wheeled-vehicles-manuals/). Armoured cars, carriers and other wheeled designs. A useful comparison with their tracked relatives.

### 🚜 Military tracked vehicles

[Browse the tracked vehicle section](https://www.military-references.com/books/military-tracked-vehicles-manuals/). Tractors, carriers and other vehicles that run on tracks.

### ✈️ Anti-aircraft warfare

[Browse the anti-aircraft section](https://www.military-references.com/books/anti-aircraft-warfare-manuals/). Material ranging from anti-aircraft guns to missile systems, including their radar and support equipment.

### ⚙️ Machine guns

[Browse the machine gun section](https://www.military-references.com/books/machine-guns-manuals/). Handbooks and manuals about machine guns and related equipment, from several countries and periods.

🌍 You’ll find documents in more than one language, including **English, Russian, Ukrainian, German and French**.

The website can change at any time, so what you receive depends on what is published when you run the program.

---

## 🌟 Why these documents are worth keeping

### 📴 They’re available offline

Once a file is on your computer, you can read it on a train, in a workshop, at a remote museum or anywhere else without a connection. No loading spinners and no searching for the page again.

### 🏛️ They help preserve history

Web pages move, sites go offline and links break. A personal copy means the material you rely on stays with you. Many technical documents were printed in limited numbers, so scans are a valuable way to keep their contents readable.

### 🔎 They’re close to the source

A summary tells you what someone concluded. A manual shows you what its readers were actually told: the procedures, the warnings, the terminology and the diagrams. That’s excellent material for checking claims found elsewhere.

### 🔧 They support restoration and conservation

Maintenance manuals and parts lists can help restorers and museum staff identify components, understand how assemblies fit together and record original configurations. Always pair old instructions with modern safety practice and qualified advice.

### 🎨 They improve models, art and games

Drawings, photographs and descriptions help you place a hatch, a wheel or a fitting correctly. If accuracy matters to your diorama, illustration or game asset, a primary reference is a great friend.

### 🧠 They teach engineering thinking

Manuals explain complex machines in layers: what a system is for, how it’s built, how it’s looked after and what can go wrong. Students can learn a lot about systems design and maintainability by reading that structure.

### ✍️ They’re a lesson in technical writing

How do you explain something complicated to a busy reader? Notice the numbered steps, the labelled figures and the placement of warnings. Some solutions are elegant, others less so, and both are instructive.

### 🌐 They let you compare traditions

Reading documents from different countries and decades side by side shows how design priorities and documentation styles differ and change.

### 🗣️ They build specialised vocabulary

Translators and language learners can see technical terms used in context, which is far more helpful than a word list.

### 🔍 They become searchable, where text allows

PDFs that contain a text layer can be searched in seconds. Scanned pages without one can be processed with optical character recognition (OCR) software first.

---

## 🙋 Who will enjoy this

| You are…                         | What you might get from it                      |
| -------------------------------- | ----------------------------------------------- |
| 📜 A history enthusiast          | Primary material to go beyond summaries         |
| 🏺 A museum volunteer or curator | Background for labels, records and conservation |
| 🔧 A restorer or collector       | Help identifying parts and configurations       |
| 🧩 A scale modeller              | Visual details and proportions                  |
| 🖌️ An illustrator or game artist | Reference for believable designs                |
| 🎓 A student or researcher       | Sources to cite and compare                     |
| 🗞️ A writer or journalist        | A way to check technical claims                 |
| 🌍 A translator                  | Terminology in real context                     |
| 🐹 A Go learner                  | A compact, commented program to study           |

---

## 🚀 Quick start

### ✅ What you need

- 🐹 [Go](https://go.dev/dl/) **1.22 or newer**
- 🌱 [Git](https://git-scm.com/), to clone the repository
- 💾 Plenty of free disk space, since some manuals are well over 100 MB
- 🌐 A reasonably stable internet connection

### 1️⃣ Check your Go version

```bash
go version
```

### 2️⃣ Clone the repository

```bash
git clone https://github.com/PrajwalKoirala638/military-references-com-documentation.git
cd military-references-com-documentation
```

### 3️⃣ Run the downloader

```bash
go run main.go
```

That’s it! 🎉 A `PDFs/` folder is created in the directory you ran the command from.

### 4️⃣ Stop and continue whenever you like

Press `Ctrl+C` to stop. Run the same command later: finished files are skipped, and unfinished `.part` files are continued when the server supports it.

### 💡 Optional: save the log

```bash
go run main.go 2>&1 | tee run.log
```

---

## ⚙️ How the downloader works

1. 🔎 **Scan:** it reads each category page and collects links ending in `.pdf`.
2. 🧹 **Tidy:** repeated links are listed only once.
3. 🏷️ **Name:** each link gets a clean, stable file name.
4. 👀 **Check:** if a non-empty file with that name exists, no request is sent for it.
5. ⬇️ **Download:** data goes into a `.part` file first.
6. ✅ **Verify:** a new download must begin like a PDF, and its size is compared with the size the server reports.
7. 📦 **Finish:** the `.part` file is renamed to its final name.
8. 📊 **Report:** you get totals for downloaded, skipped and failed files.

### 🐢 Gentle by design

Files are downloaded **one at a time**, with a short pause after each successful download.

### 🔁 Retries and resuming

Temporary request problems are tried up to 3 times. Interrupted transfers are resumed, and the program gives up on a file after 5 attempts in a row that add no new data. Each request has a time limit of 30 minutes.

### 🔧 Settings you can change

These constants live at the top of `main.go`:

| Constant                  | Default                     | Meaning                                     |
| ------------------------- | --------------------------- | ------------------------------------------- |
| `downloadDirectory`       | `PDFs`                      | Where files are saved                       |
| `userAgent`               | A Chrome on ChromeOS string | What the program sends as its identity      |
| `maximumAttempts`         | 3                           | Tries for one request                       |
| `maximumStalledAttempts`  | 5                           | Transfers without progress before giving up |
| `maximumTransferAttempts` | 500                         | Upper limit of resume requests per file     |
| `maximumFileNameBytes`    | 200                         | Limit used to keep names short              |
| `delayBetweenAttempts`    | 5 seconds                   | Base wait before retrying a request         |
| `delayBetweenDownloads`   | 1 second                    | Polite pause                                |
| `maximumRequestDuration`  | 30 minutes                  | Time limit for one request                  |

The list of pages is in `categoryPageAddresses`.

---

## 🔤 Understanding file names

Names use only `a-z`, `0-9` and `_`, followed by `.pdf`.

- 🔡 Capital letters become lowercase.
- 🧽 Spaces, punctuation and non-English letters are treated as separators.
- ➖ Several separators in a row become a single `_`.
- 🚫 Names never start or end with `_`.
- 🔑 An eight-character code, made from the file’s link, is added at the end.
- 📄 If nothing usable remains, the name starts with `document_`.

For example, `M2HB_FM_23-65_C2_2002.pdf` becomes `m2hb_fm_23_65_c2_2002_` followed by the code and `.pdf`.

**Why the code?** Different manuals can end up looking identical after cleaning, especially when Cyrillic text is removed. The code keeps them apart, and because it comes from the link, you get the same name on every run.

---

## 📋 Reading the logs

The program logs at debug level, so you can see what it’s doing.

| Message                 | Meaning                                             |
| ----------------------- | --------------------------------------------------- |
| `sending request`       | A page or file is being requested                   |
| `received response`     | The server answered                                 |
| `skipped existing file` | You already have it 👍                              |
| `transfer incomplete`   | The connection ended early, and resuming may follow |
| `saved file`            | A download finished ✅                              |
| `download failed`       | That file couldn’t be completed this time           |
| `finished`              | The totals for the run                              |

To list only the problems from a saved log:

```bash
grep level=ERROR run.log
```

If any page or file fails, the program ends with a non-zero exit code, which is handy in scripts.

---

## ☁️ Syncing with Git

`upload.sh` watches a repository and takes care of committing and pushing files.

### ✨ Highlights

- 🔬 Validates new or changed PDFs.
- 🗜️ Compresses them with Ghostscript, smallest first.
- ✂️ Splits PDFs longer than 25 pages into blocks, then merges them with QPDF.
- ⏳ Waits for a file to stop changing before using it.
- 📤 Pushes at 100 files, about 1 GB or 12 hours, whichever comes first.
- 🔁 Retries failed pulls and pushes with growing pauses.

### 🧰 Requirements

Bash 4.4 or newer, Git, Ghostscript and QPDF. On Debian or Ubuntu:

```bash
sudo apt install git ghostscript qpdf
```

### ▶️ Run it

```bash
bash upload.sh
```

> ⚠️ **Please read before running!** The script can **permanently delete PDFs** it considers damaged, including files tracked by Git, and compression changes your files. Keep a backup of anything you can’t replace.

---

## 🗃️ Organising your library

- 📑 **Keep an index:** a spreadsheet with the file name, the real title, the language and your notes is very helpful, especially where Cyrillic titles were removed from names.
- 🔗 **Keep your log:** it connects each link with the run that fetched it.
- 💽 **Back up:** an external drive protects you from accidents.
- 🔍 **Try OCR:** tools such as OCRmyPDF can add searchable text to scans.
- ⭐ **Bookmark favourites:** most PDF readers let you mark important pages.
- 🧾 **Cite carefully:** note the title, year, publisher and where you found the document.

---

## 📖 Reader’s glossary

| Term                | Meaning                                                  |
| ------------------- | -------------------------------------------------------- |
| **TM**              | Technical Manual, a common US designation                |
| **FM**              | Field Manual                                             |
| **MCTP / MCWP**     | US Marine Corps tactical or warfighting publications     |
| **ZDv**             | _Zentrale Dienstvorschrift_, a German service regulation |
| **IFV**             | Infantry fighting vehicle                                |
| **BMP**             | Russian abbreviation for an infantry fighting vehicle    |
| **SPG**             | Self-propelled gun                                       |
| **GMC**             | Gun Motor Carriage                                       |
| **MLRS**            | Multiple launch rocket system                            |
| **Руководство**     | Manual or guide (Russian)                                |
| **по ремонту**      | On repair (Russian)                                      |
| **по эксплуатации** | On operation (Russian)                                   |
| **Чертежи**         | Technical drawings (Russian)                             |
| **Альбом**          | Album, often of figures or photographs                   |
| **Посібник**        | Handbook or guide (Ukrainian)                            |
| **Кулемет**         | Machine gun (Ukrainian)                                  |

---

## 🛠 Troubleshooting

### 🔌 “unexpected EOF” or “connection reset”

The connection ended early. Run the program again so it can continue. If it keeps happening, try another trusted network or try later.

### 🚫 “403 Forbidden” or “429 Too Many Requests”

The server is refusing or limiting requests. Stop, wait and respect the site’s wishes rather than trying to push through.

### ❓ “404 Not Found”

The file may have moved or been removed. Check the category page in your browser.

### 🧾 “response is not a PDF”

The server sent something else, often an error page. Nothing is saved as a finished PDF.

### 📉 A page shows `pdf_links=0`

The website’s layout may have changed, or the links may now be on other pages.

### 💾 Disk space errors

Free some space and run again.

### 🐹 Go reports a language version error

Update Go to 1.22 or newer.

---

## 💬 Frequently asked questions

**Does it download ZIP or DJVU files?**
No. Only links ending in `.pdf` are collected.

**Will it download the same file twice?**
Files that already exist under the expected name are skipped. A changed link produces a new name.

**Does it notice updated files?**
No. If a document changes but keeps the same link, delete your copy and run again.

**Can I add another category?**
Yes. Add its address to `categoryPageAddresses`.

**Can I download several files at once?**
The program is intentionally sequential, which is simpler and lighter on the server.

**Why are some names just numbers and codes?**
Only English letters and digits are kept, so a title written entirely in Cyrillic loses its words.

**Does it work on Windows or macOS?**
The Go program is written with portable standard library features. The shell script needs a suitable Bash environment, and was not written for Windows Command Prompt.

---

## 🔐 Security

The downloader **does not verify TLS certificates**. This was chosen because the source site’s certificate had expired.

That means someone on your network could pretend to be the website and send altered files. To lower the risk:

- 🏠 Use a network you trust, not public Wi-Fi.
- 🛡️ Keep your PDF reader up to date.
- 🧪 Treat downloaded files with the same care as any file from the internet.
- 🔄 Once the site has a valid certificate, remove `InsecureSkipVerify` from `main.go`.

The beginning-of-file check confirms that something looks like a PDF. It does **not** prove that the file is safe.

---

## ⚖️ Responsible use

- 📜 The [MIT License](LICENSE) covers this project’s **code**. It gives no rights to the manuals, which belong to their respective owners.
- 📤 Check that you’re allowed to share a document before uploading it to a public repository.
- 🤝 Respect the source website’s terms and server capacity.
- 🌐 Follow the laws that apply where you live, including any on controlled technical information.
- 🕰️ Treat old manuals as **historical references**. Procedures may be outdated or dangerous to follow.
- ⚠️ Never work on weapons, ammunition or heavy equipment based only on an old document.
- 🕊️ Remember that this history involves real people, and approach it with respect.

---

## 🤗 Contributing

Contributions are warmly welcome, from first-timers too!

- 🐛 **Report a bug:** include the command you ran and the relevant log lines.
- 💡 **Suggest an idea:** tell us what would make your research easier.
- 📝 **Improve the docs:** even a fixed typo helps.
- 🔧 **Send a pull request:** keep changes focused and explain why they matter.

Please remove personal details, such as your user name or local network address, from logs before sharing them.

---

## 💖 Thank you

Thank you for visiting. We hope your library helps you learn something new, settle a curious question or get one more detail exactly right. Happy reading! 📚✨
