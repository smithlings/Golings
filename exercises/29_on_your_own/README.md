# On your own

The chapters before this one each had a subject. This one has none. Each exercise
is a piece of work as you could get it from somebody, and you decide what it needs.

| Exercise | What you get |
| --- | --- |
| 01_last_searches | a page that works, and a change request |
| 02_ready_to_run | a server for your laptop, which has to run somewhere else |
| 03_from_an_empty_folder | a brief, and no code |

## Who starts your program

You start a program in a terminal, read what it prints and stop it with Ctrl+C. On
a server, another program does that. Two common ones are systemd, which most Linux
systems use to start their services, and Docker, which runs a program in a
container: closed off, with its own files. You tell each of them in a file what to
do. Here is one of each for 02_ready_to_run, so that you have seen them.

These files are written after the documentation of
[systemd](https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html) and
[Docker](https://docs.docker.com/reference/dockerfile/). Nothing here was run with
systemd or Docker, so read them as an explanation and not as something to copy.

### A service file

It has three parts: `[Unit]` says what this is, `[Service]` how to run it, and
`[Install]` when to start it without being asked.
`/etc/systemd/system/hutbook.service`:

```ini
[Unit]
Description=Guest book of the hut

[Service]
ExecStart=/usr/local/bin/hutbook
Environment=HUT_ADDR=127.0.0.1:8080
Environment=HUT_DATA=/var/lib/hutbook
User=hutbook
TimeoutStopSec=10
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

| Line | What it is for |
| --- | --- |
| `Description` | the name that people see in lists and logs |
| `ExecStart` | the program, with its full path |
| `Environment` | one setting. Your program reads it with `os.Getenv` |
| `User` | who the program runs as. Without this line that is root, who may do everything |
| `TimeoutStopSec` | the stop limit, in seconds |
| `Restart=on-failure` | start it again after a code other than 0 or a crash. An end by SIGTERM is neither |
| `WantedBy` | start it together with the computer, once you have run `systemctl enable hutbook` |

`multi-user.target` is systemd's name for a computer that has started and is ready
for its users. The user `hutbook` has to exist, and has to be able to write to
`/var/lib/hutbook`. Then these two commands, run as root, make systemd read the file
and start the program:

```sh
systemctl daemon-reload
systemctl start hutbook
```

### A container file

From this file Docker builds an image: your program, packed together with everything
it needs to run. A container is started from an image, as often as you like.
`Dockerfile`:

```dockerfile
FROM golang:1.27 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -ldflags "-X main.version=v1.4.2" -o /hutbook .

FROM scratch
COPY --from=build /hutbook /hutbook
USER 1000
ENV HUT_ADDR=:8080 HUT_DATA=/data
ENTRYPOINT ["/hutbook"]
```

| Line | What it is for |
| --- | --- |
| `FROM golang:1.27 AS build` | a first container that has Go, only for building |
| `WORKDIR`, `COPY . .` | the folder to work in, and your code copied into it |
| `RUN` | the build. cgo lets Go call C code. Without it, the program needs no other files to run, and the next container has none |
| `FROM scratch` | the second container, which starts empty. Only this one is kept |
| `COPY --from=build` | takes the program, and nothing else, from the first one |
| `USER` | who the program runs as. The number has to be allowed to write in `/data` |
| `ENV` | settings. Whoever starts the container can change them |
| `ENTRYPOINT` | the program to start |

Inside a container, `127.0.0.1` is the container itself. That is why the address here
is `:8080`. In the folder with the program and its go.mod, the first command builds
the image and names it `hutbook`, and the second one starts it:

```sh
docker build -t hutbook .
docker run -p 8080:8080 -v /srv/hutbook:/data hutbook
```

- `-p` connects port 8080 of the computer to port 8080 of the container. Without it,
  nobody reaches the program from another computer.
- `-v` connects the folder `/srv/hutbook` of the computer to `/data`. Without it, the
  book is gone together with the container.

### The stop limit

Both ask your program to end by sending the signal SIGTERM, and wait. If it still
runs when the time is up, they end it with SIGKILL, which no program can notice.
Docker waits 10 seconds unless you say otherwise. systemd waits 90 seconds, and here
the file says 10. The limit has to be longer than the time your own program allows
itself, which is 5 seconds in 02_ready_to_run.

### Who receives SIGTERM

systemd sends it to all processes of the service. `docker stop` sends it to one: the
first process in the container. So it matters which one that is.

Linux treats this first process in its own way: the documentation of Docker says that
it ignores SIGTERM unless it is written to do something about it. Every Go program is:
its runtime has code for this case and ends the program with code 143. So without
`signal.NotifyContext` your program is gone at once there too. Programs in other
languages may go on until the time is up, and then they are killed.

- `ENTRYPOINT ["/hutbook"]` starts your program directly, and it gets the signal.
- `ENTRYPOINT /hutbook` starts a shell, `/bin/sh -c`, and the shell starts your program.
  Docker's documentation says that your program then gets no SIGTERM from `docker stop`.
  It is killed when the time is up, in the middle of whatever it does. (In a container
  from `scratch` there is no shell, so it would not even start.)

### No secrets in these files

The hut has no password. If your program needs one, do not write it here:

- These files are usually in git, and what git once had stays in its history.
- Anybody who has the image can read an `ENV` line with `docker inspect`.
- Other users of the computer can ask systemd for the `Environment` of a service. Its
  documentation says that such variables are not suitable for secrets.

Give a secret to the program at the start, from a place made for it. systemd has
`LoadCredential` for that. For a secret that only the build needs, Docker has
`RUN --mount=type=secret`.

## What this form cannot teach

A test can start your program and read its answers. It cannot give you:

- A real server, with accounts, names, certificates, a firewall, a bill and a disk
  that fills up.
- A program that you keep alive for months, and somebody who calls at night.
- Git with other people: a push that is refused, a review, a disagreement.
- Taste. A test accepts a badly built program if it does the right thing. Only
  a reader can tell you.

So show somebody your code, and put something small on a real server.
