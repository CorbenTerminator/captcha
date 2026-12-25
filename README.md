# CAPTCHA Generator

We built this project for Avito Tech’s New Year challenge.

We’re building a CAPTCHA generator with one goal: to create challenges that people can solve easily and bots struggle to solve reliably.

## Run the demo

Start Docker Desktop or Docker Engine. From the repository root, run the following command with GNU Make. Docker builds the server with Go 1.27 and publishes its HTTP port. You can run the demo without installing Go.

```sh
make demo
```

Open [the motion CAPTCHA](http://127.0.0.1:3000/). The port is published on the loopback interface by default. Press Ctrl+C to stop and remove the container.

To use another port, run `make demo 2343` and open [the demo on port 2343](http://127.0.0.1:2343/). You can also set the cooldown with `make demo 2343 COOLDOWN=30s` or specify the full bind address with `make demo ADDR=127.0.0.1:3002`.

With Docker alone, the equivalent commands for the default settings are

```sh
docker build -t captcha-demo:local .
docker run --rm --init -p 127.0.0.1:3000:3000 captcha-demo:local
```

The animation shows three moving symbols from a pool of six. Choose them in order during or after playback. Replay keeps the same clip and partial answer. The third choice submits the attempt. Each wrong answer loads a fresh set of symbols. Three wrong submissions trigger a one-minute pause by default. For this anonymous, single-process demo the motion check shares a server-side budget across requests from the same peer IP (including tabs and refreshes). A correct answer clears the budget. Idle budgets expire after 24 hours, or after the configured pause if longer.

## Repository layout

| Path | Responsibility |
| --- | --- |
| `cmd/demo/` | Starts the HTTP server and connects the generator, store, service, and web handler. |
| `internal/motion/` | Renders dot patterns for the three-symbol sequence and supplies the matching button icons. |
| `internal/challenge/` | Issues challenge IDs, sets expiry, and verifies answers. Defines the storage operations it needs. |
| `internal/memory/` | Stores pending answers in process memory and removes each answer atomically on submission. Restarting the process clears pending challenges. |
| `internal/web/` | Serves the embedded HTML form and handles submissions. |

Each challenge expires after five minutes. The browser receives a rendered sequence, six button icons and a single-use ID. The server verifies the order. The [research report](REPORT.md) records the experiments behind this design.

## Development commands

Local development targets (`demo-local`, `build-local`, testing, analysis and formatting) require Go 1.27 or newer.

| Command | Purpose |
| --- | --- |
| `make` or `make demo` | Build the image and run the demo in Docker. |
| `make build` | Build the Docker image tagged `captcha-demo:local`. |
| `make demo-local` | Start the server with local Go. |
| `make build-local` | Compile the standalone server to `bin/captcha-demo` with local Go. |
| `make test` | Run all tests. The assertions use `testify/require`. |
| `make test-race` | Run all tests with the race detector. |
| `make cover` | Run tests and print coverage by package. |
| `make vet` | Run Go static analysis. |
| `make lint` | Run golangci-lint v2 with the standard linters and `wsl_v5` spacing checks. Use a linter built with Go 1.27 or newer. |
| `make fmt` | Format Go source files. |
| `make check` | Run static analysis and race-enabled tests. |
| `make help` | List the available commands. |
