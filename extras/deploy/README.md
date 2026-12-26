# The extra pack deploy

Three exercises on what a program needs before somebody else runs it: a server in another house, a colleague, or a
program that starts and stops copies all day. Set the pack up with `go run ./cmd/golings setup deploy`, and start with
`go run ./cmd/golings watch deploy`. The exercises need only Go.

| Exercise | What it is about |
| --- | --- |
| 01_theatre_mail | settings from outside, and a key that nobody gets to see |
| 02_tide_table | "I am alive" and "send me requests" are two answers |
| 03_last_orders | the end of a program that still has work |

They are for after chapter 18. Some of it builds on earlier exercises. 16_project_layout/08_config_at_startup reads settings and
tells all mistakes at once. 18_http_server/06_graceful_shutdown and 29_on_your_own/02_ready_to_run finish the requests that run.
New here are the secret, the two answers, and the work that no request waits for.

"The manager" is the program that runs yours: systemd on a server, Docker, or Kubernetes. The facts below are from the
documentation of Docker and Kubernetes, read in December 2026.

## Settings and secrets

- What differs from place to place comes from outside, so that the same build runs everywhere. Environment variables are the
  usual way.
- A program that cannot work with its settings says so at the start and ends. Otherwise the mistake shows at night, when the
  setting is needed for the first time.
- A secret opens something: a password, a key, a token. It does not belong into the code, the image or the log.
- Managers can hand over a secret as a file. The variable then holds the path, and its name ends in `_FILE` by habit, as in
  `MAIL_KEY_FILE=/run/secrets/mail_key`. [Docker Compose](https://docs.docker.com/compose/how-tos/use-secrets/) puts secrets into
  `/run/secrets/`. A variable is easier to see for others than a file: it is handed on to every program that yours starts.
- An error about a setting has the name of the setting, and not its value or the path of the file: somebody may have put the key itself
  there.
- A type of its own keeps a secret out of texts. It needs three methods. fmt asks for `Format`, with every verb. `String` and
  `GoString` are not enough there: `%d` asks neither, and prints the text of the value. encoding/json and log/slog ask for `MarshalText`. And a
  panic with the secret asks for `String`, not for `Format`.

## Alive and ready

[Kubernetes](https://kubernetes.io/docs/concepts/workloads/pods/probes/) asks a program two questions, and other managers have the same
two:

- Is it alive (`/livez`)? If the answer stays no, the manager starts the program again. So no is right only for something that a
  new start repairs, such as goroutines that wait for each other for ever.
- Is it ready (`/readyz`)? If the answer is no, no requests come until it is yes again. That is for the time of the start, for the
  end, and for the time in which something is missing that the program needs.

The documentation warns that a wrong answer to the first question can make a small trouble large: copies are stopped, the others get
more work, and are stopped too. For a program that needs long to start, Kubernetes has a third question, the startup probe.

## The end of a program

A manager stops a program with the signal SIGTERM. If it is still there after a while, it is killed, and nothing in it runs any more. This time
is 10 seconds for [docker stop](https://docs.docker.com/reference/cli/docker/container/stop/) on Linux and 30 seconds in Kubernetes, and both
can be changed. The limit in your program has to be a few seconds shorter.

Kubernetes sends the signal
[at the same time](https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/) as it takes the program out of the list of those that get
requests. The news needs a moment to reach everybody. So requests still come in after the signal, and a program that
closes at once turns them away. Kubernetes counts a program that stops as not ready by itself. The no of `/readyz` is for all other
managers and load balancers, which only know what they are told.

This is what main looks like around the functions of the exercises. We have tried it with a real SIGTERM, on Linux:

```go
func main() {
	cfg, err := Load(os.LookupEnv, os.ReadFile)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		log.Fatal(err)
	}
	// For the 30 seconds of Kubernetes. For the 10 of docker stop, take 3 and 8, or start with docker run --stop-timeout 30.
	if err := Run(ctx, ln, shop, jobs, Timing{Notice: 5 * time.Second, Limit: 25 * time.Second}); err != nil {
		log.Fatal(err)
	}
}
```

## A Dockerfile

**We have never built this image.** There was no Docker where this pack was written. Only the line with `go build` was tried, outside of
Docker. The rest comes from the documentation. If it does not work, please tell us.

```dockerfile
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /shop ./cmd/shop

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /shop /shop
ENTRYPOINT ["/shop"]
```

- There are two parts, and only the second one is delivered. The compiler and your source stay behind. The base image of
  [distroless](https://github.com/GoogleContainerTools/distroless) is about 2 MiB and has no shell.
- `CGO_ENABLED=0` makes a program that needs no C library, because the second image has none.
- go.mod and go.sum are copied first. As long as they stay the same, Docker does not download the modules again.
- `:nonroot` means that the program does not run as root. It cannot listen on a port below 1024 everywhere, so take 8080.
- Without the brackets in `ENTRYPOINT`, Docker starts a shell and the shell starts your program. This image has no
  shell, so nothing would start at all. In an image that has one, SIGTERM
  [goes to the shell](https://docs.docker.com/reference/dockerfile/#entrypoint), and your program is killed in the middle of its work.
- No secret stands in it. Whatever you copy into an image can be read by everybody who gets the image.

To go back to the version before, you need its image. So give each build a name of its own, such as the version or the commit, and
not only `latest`. And the version before has to understand the database as it is now. 19_databases/17_rename_without_a_break is
about that.
