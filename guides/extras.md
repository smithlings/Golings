# Extra packs

A pack is a part of the course beside the core. Most need something installed. It is off until the learner
sets it up. The Go and the TypeScript course have the same commands, words and behaviour. Where
this page says `golings`, the other course has its own name and command.

## The packs

- `tracing`: three exercises for after chapter 18. Spans, one request through two services, and
  what never belongs in a trace. It needs only Go modules. Nothing is sent anywhere.
- `deploy`: three exercises for after chapter 18. Secrets from outside, "alive" and "ready", and
  stopping without lost work. It needs only Go. Its README shows a Dockerfile that has never been built.
- `postgres`: five exercises for after chapter 19. A move from SQLite, bad rows in one
  transaction, isolation, changing a busy table, and reading a query plan. It starts a server of its own
  and leaves other databases alone. Tested only with the Postgres 17 programs on Linux.

`go run ./cmd/golings setup postgres` shows each step with its command and asks before it does
anything. `setup postgres --remove` undoes it.

## Layout

```
extras/<pack>/go.mod              a module of its own, so the core gets no dependency
extras/<pack>/README.md           what the exercises need to know
extras/<pack>/exercises/NN_idea/  no chapters
extras/<pack>/solutions/NN_idea/  as in the core: HINTS.md, testdata/wrong, testdata/sound
extras/<pack>/internal/           helpers of the tests, and the test at the end of setup
.golings/extras/<pack>/           progress in the pack, the file `on`, and what setup made
```

A learner writes `postgres/01_port_from_sqlite`. A part of the name, or the path that the shell
completes, works too. In a pack, `.golings/extras/<pack>/` replaces `.golings/` for hints,
predictions and stages.

## Commands

| Command | What it does |
| --- | --- |
| `extras` | lists the packs: name, on or off, what it teaches, what it needs, the download size, the next command |
| `setup <pack>` | sets the pack up, or starts its service again |
| `setup <pack> --remove` | undoes what setup made |
| `setup --help`, `setup -h` | explains the two |
| `watch <pack>`, `list <pack>` | as in the core, for this pack only |
| `run <pack>/<exercise>`, `hint <pack>/<exercise>` | as in the core |
| `verify <pack>`, `verify <mode> <pack>`, `verify <mode> <pack>/<exercise>` | for authors. The pack does not have to be on |

A pack that is off does not appear in `watch`, `list`, `run`, `hint`, `drill` or any `verify`
without its name. Naming it gives the command that sets it up:

```
golings: the pack postgres is off. To set it up: go run ./cmd/golings setup postgres
```

When a pack is on:

- `list` prints the core with its own count as before, and then the pack with a separate count.
- `watch` asks after the last exercise of the core: `The extra pack postgres is on. Go on with it?
  yes or no: `. If nobody can answer, it prints the command instead.
- A part of a name is looked for in the core first, and then in the packs.

## Setup

`extras` shows "on" when setup has come to its end once. Each step prints:

```
Step 2 of 5: the Go driver
  Why:     what it is for
  Check:   what was found
  Delete:  a folder that goes first, only when there is one
  First:   what golings does before the command, only when the command needs it
  Command: the exact command, as it runs in the folder of the repo
  Do this now? yes or no:
  Done:    what the same check finds afterwards
```

- If the check finds that the step is done, there is no command and no question.
- A command without a `First:` line works when pasted. With one, it needs what golings does before it: for
  `initdb` the file with the password, for `docker run` the variable `POSTGRES_PASSWORD`.
- `yes` and `y` are yes, `no` and `n` are no, in any case. Anything else, an empty line too, asks again.
- `no` and Ctrl+C stop the setup, also while a command runs. What earlier steps did stays, and the
  pack is not on. The exit code is 0. If no step has done anything, it says `Nothing was done`.
- If the input is not a terminal (a pipe, a file, the null device), nothing happens at all, not even
  a check. The message goes to stderr, and the exit code is 1. There is no flag that says yes.
- If the input ends at a question, this step is not done, and the exit code is 1.
- After a command, the check runs again. If it still fails, setup stops with an error.
- An error that names its own way out, such as `--remove`, does not also say "To try again".
- Setup never runs sudo and never installs a program on the system. It prints that command, asks
  `Is it installed, and shall I look again?`, and repeats the check after a yes.
- The last step is a real test. It installs nothing, so it has no question.
- Running it again repeats the checks and goes on where something is missing. That is also how a service
  is started after a restart of the computer.

`--remove` prints each command, what it deletes and what it leaves alone, and then asks once. After
the yes it proves again what it is about to stop, because things may have changed. It leaves alone: programs, images, the module cache, the learner's code and progress. Without a terminal it
does nothing. When there is nothing to remove, it says so.

## When the service does not answer

No exercise may look wrong because a server is not running:

- `run` and `watch` look before they start the tests, and once more when the tests fail. They print `NOT RUN`, what is missing and the
  command, and no hint. `run` exits with 1. `watch` goes on by itself when the service is back. `list` shows
  `not run (postgres is not ready)`.
- The questions in PREDICT.md come first, because they need no server.
- The tests look too, for a learner who runs them without the runner, and for a server that stops in between.
  They print one line that starts with `golings: not run: `, and no test runs. The runner takes that for
  `NOT RUN`.
- `verify` modes that run tests print `skipped, needs ...` and `Nothing was checked.`, and exit with 0. `done`,
  `hints`, `headers` and `paths` only read files and always run. `verify shipped` and `verify wrong` do not count a
  test that did not run as one that failed.

## The pack postgres

| Step | Programs on the computer | Container |
| --- | --- | --- |
| 1 | finds `initdb`, `pg_ctl` and `postgres`, version 15 or later | finds `docker` or `podman`, for which `info` works |
| 2 | downloads the driver | the same |
| 3 | `initdb` in `.golings/extras/postgres/server/data` | pulls `docker.io/library/postgres:17-alpine` |
| 4 | `pg_ctl start` | `docker run`, or `docker start` later |
| 5 | the real test | the same |

With both, step 1 asks for 1 or 2. **The container way is untested**: only the order of its commands
has been checked, with a script in place of Docker. Setup says so too.

Programs count only when `initdb`, `pg_ctl`, `postgres` and `psql` are in one folder. Step 1 names what it
found and cannot use, for example `Postgres 14.9 is in ..., and the pack needs version 15 or later`, and gives
https://www.postgresql.org/download/.

`server/server.json` says where the server is. The tests look for it from their own folder upwards. It has
`way` (`programs` or `container`), `port`, `user` and `password`, and `programs` (a folder) or `tool` and
`container` (a name). Only the learner can read it.

Step 3 makes the folder as `unfinished-<random>` next to `server`, puts `server.json` in last, and
renames it to `server`. So `server` is always complete, and two setups at once do not disturb each other: the
slower one deletes its own folder and uses the other. After Ctrl+C the unfinished folder is deleted.
`--remove` deletes those that a killed setup has left.

If `server` is there and its `server.json` cannot be read, step 3 names the folder under `Delete:` and
replaces it after a yes, never before.

### Nothing is stopped or deleted unless it is ours

A port, a file and a process number prove nothing. Each can belong to somebody else by now.

- **A server is ours** when it takes our password and runs on our data folder. To find that out, golings makes an
  empty file with a random name in our data folder and asks the server for it (`pg_stat_file`). Only a server on this
  very folder sees it. The path in `data_directory` proves nothing and is only for the message: after a rename the server goes on
  naming the old path, and a copy of the repo can be there by now. If the login or the question fails, or `psql` is
  missing, the server is not ours.
- **Tests that are started by hand** check a server from the programs in the same way. For a container they check
  only the password. The runner looks at the labels too.
- **`pg_ctl stop` runs only** for a server that is ours at that moment, and only when the number in
  `postmaster.pid` is its process. `pg_ctl` sends a signal to that number and checks nothing. The proof: the
  process that answers our login is a child of it (`pg_backend_pid()`, then `ps -o ppid=`). Windows has no `ps`, so
  there the start time and the name of the program have to match. That is untested.
- **Without a readable `server.json`** there is no proof, so `pg_ctl stop` never runs.
- **Our folder is deleted** only when no server can be running on it. That is so when `postmaster.pid` is
  missing, names the folder of another copy whose `postmaster.pid` has the same number, or has the number of no
  process or of a program that is not Postgres. Otherwise nothing is stopped or deleted, and the learner gets one command, `rm` for this
  `postmaster.pid`. No other program notices that. A server on this folder ends by itself within two
  minutes (measured with Postgres 17: 11 to 95 seconds). After that, `--remove` works.
- If `server` is a link, it stays, and so do what it leads to and the server there. This is looked at first.
  The message says how to stop that server, if one runs there, and then how to delete the link. Setup refuses too.
- If `.golings`, `extras`, or the folder of a pack in one of them is a link, setup and `--remove` do nothing, for every pack. Otherwise
  they would write and delete in a folder of somebody else.
- **A container is ours** when it has the name in `server.json` and two labels: `golings.pack=postgres` and
  `golings.folder=<the full path of .golings/extras/postgres>`. The name is `golings-postgres-` and 12 random
  letters or digits. Any other container is left alone. If Docker does not answer, nothing is removed, because the
  container would be forgotten.
- **A copied repo** has the same `server.json`. The folder and the label tell the two apart, so the copy never
  uses or stops the server of the original.

If an old `postmaster.pid` has the number of a running program, Postgres refuses to start. Step 4 then names
that program and `--remove`, which works in this case. If the program is our own server and it only hangs, `--remove`
changes nothing, and setup finds it again when it goes on.

If the server does not start for another reason, such as databases that a power cut has broken, the message says that
they hold nothing that the learner needs, and names `--remove`. The same goes for a container that does not start
again, for example because somebody else has its port.

Other rules:

- The port is the first free one from 54329 on. If somebody has taken it when the server should start, step 4
  chooses the next one, shows the new command and asks again. The new port goes into `server.json` only when
  `postmaster.pid` has it too, so a server that hangs keeps its old one there. The server listens on 127.0.0.1 and has no
  socket. The password is random.
- Environment variables that start with `PG` are not passed on. The driver and the programs would read them.
- One round of all tests should write little, because learners have old disks too. Making a database writes
  about 15 MB, so each test process takes the first database `exercise_<n>` whose lock (`pg_try_advisory_lock`) is
  free, and makes it only if it is not there. It stays for the next run. Each test has a schema `test_<random>` in
  it, chosen with `search_path` in the address. At the end of a test, its other connections are ended and the
  schema is dropped. A schema in a free database is left from a killed test and is dropped at the next start. A
  database above 30 MB is made anew.
- The server gets settings for throwaway data: `fsync`, `synchronous_commit`, `full_page_writes`, `wal_init_zero` and
  `autovacuum` off, `wal_level = minimal`, `max_wal_senders = 0`, `max_wal_size = 64MB`, `min_wal_size = 32MB`,
  `checkpoint_timeout = 30min`. **Never use them for a real database**: a power cut can break it for good. Setup,
  `postgresql.conf` and the README of the pack say so.

Rejected: [embedded-postgres](https://github.com/fergusstrange/embedded-postgres) (v2.0.1, MIT, maintained). It
downloads 40 to 93 MB of programs, depending on the system, and exists only for Go.

## A pack without a service

`tracing` needs only Go modules. `usesModules` in `cmd/golings/modules.go` gives such a pack its setup, in two steps:

1. The modules. The check asks Go for them with `GOPROXY=off`, so it finds them only in the module cache. The command is
   `go -C extras/<pack> mod download`.
2. The real test, `go -C extras/<pack> run ./internal/try`, without a question.

Nothing runs afterwards, so nothing has to be started again. `--remove` deletes only the file `on`, after one question, and says that
the modules and the learner's code and progress stay. If the modules are gone from the cache, the exercises are `NOT RUN`, and
the message names the setup.

`deploy` needs not even modules. Its setup has only the real test, as step 1 of 1, and it is never `NOT RUN`. It says "This pack installs
nothing" in place of "Nothing is done before you answer yes", because it asks nothing. What needs an
image is in its README, marked as not tried.

## Adding a pack

Add a `pack` to the list in `cmd/golings/extras.go`, with functions for setup, removal and "what is missing", or
`usesModules` for all three, and the folder `extras/<pack>`. For its exercises, [writing-exercises.md](writing-exercises.md) holds. Then:

```
go run ./cmd/golings verify solutions postgres
go run ./cmd/golings verify paths postgres
```

A text in a pack may name exercises of the core. `verify paths` without a pack does not read the packs, so run it
for each pack after you renumber a chapter.
