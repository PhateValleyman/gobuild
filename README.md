# gobuild

`gobuild` is a small helper tool written in **Go (≤ 1.19.3)** that simplifies building Go projects and managing dependencies.  
It acts as a **drop-in wrapper** around `go build`, adding smart defaults and convenience features.

Repository:  
👉 https://github.com/PhateValleyman/gobuild

---

## ✨ Features

- Automatically runs:
  ```bash
  go build -x -trimpath

Detects vendor/ directory automatically

Adds -mod=vendor when vendor/ is present

Can download and vendor dependencies

Initializes go.mod automatically from .git/config

Fully colored ANSI output

Uses only the Go standard library

Compatible with Go 1.19.3 and older



---

📦 Installation

Build from source

git clone https://github.com/PhateValleyman/gobuild

cd gobuild
go build

Install system-wide

cp gobuild /usr/local/bin/

or:

go install


---

🚀 Usage

Build current project

gobuild

Builds the Go project in the current directory

Automatically detects vendor/

Uses:

-mod=vendor

when applicable



---

Vendor dependencies

gobuild --vendor

Behavior

If go.mod exists:

go mod vendor -v

If go.mod does not exist:

1. Reads .git/config


2. Extracts repository URL


3. Runs:

go mod init <repository-path>
go mod vendor -v




Example repository URL conversion:

https://github.com/PhateValleyman/gobuild
→ github.com/PhateValleyman/gobuild


---

🧾 Command-line Options

Option	Description

-v, --version	Show gobuild version
-h, --help	Show help / usage
--vendor	Download and vendor dependencies



---

🖥️ Version Output

gobuild v1.0
by PhateValleyman
Jonas.Ned@outlook.com


---

🎨 Colored Output

All output is colorized using ANSI escape codes:

🟢 Green – successful steps

🟡 Yellow – informational messages

🔵 Blue – usage/help

🔴 Red – errors



---

🧩 Requirements

Go ≤ 1.19.3

Git repository (required only for --vendor without go.mod)



---

📄 License

MIT License


---

👤 Author

PhateValleyman
📧 Jonas.Ned@outlook.com


---
