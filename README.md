# net-cat

This project consists on recreating the NetCat in a Server-Client Architecture that can run in a server mode on a specified port listening for incoming connections, and it can be used in client mode, trying to connect to a specified port and transmitting information to the server.

Standard packages used only.

Make sure your Go version is **1.24.2** or above

## Program start:

1. Clone project: `git clone https://01.tomorrow-school.ai/git/bsagidan/net-cat.git`
2. Open directory: `cd net-cat`
3. Start the app: `go run cmd/main.go` or `make run` which start's server on port 8989 by default
4. Optionally you can run with custom port `go run cmd/main.go "port"` for example `go run cmd/main.go 2525`

If something doesn't work contact **Telegram**: **_@slackerkid_**

## Project structure:

1. **cmd/** - main.go file
2. **internal/**
   - **app** - deps injection
   - **transport** - tcp transport layer
   - **service** - service layer
   - **model** - domain types
4. **Makefile** - commands for running the app

---

Made by Bakhtiyar.S, Adam.B
