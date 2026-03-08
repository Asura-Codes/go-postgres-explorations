# Learn PostgreSQL with Go

20 small labs for developers who know simple SQL and want to see what else PostgreSQL can do. They start with
transactions and locks and end with replication and failover. Each lab shows one idea, runs on your own computer and has
a short summary.

Created by Asura Codes with the support of AI tools.

## Labs

| Topic | Lab | What it shows |
|---|---|---|
| Rows, transactions and locks | [1](lab01/summary.md) | Tenant isolation with row-level security |
|  | [2](lab02/summary.md) | Relations, a transaction and a category tree |
|  | [3](lab03/summary.md) | Leaderboard with a materialized view and LISTEN/NOTIFY |
|  | [4](lab04/summary.md) | One transaction and an advisory lock |
|  | [5](lab05/summary.md) | Pessimistic and optimistic locking |
| Indexes and search | [6](lab06/summary.md) | Log search with a BRIN index and row-level security |
|  | [7](lab07/summary.md) | A movie catalogue with JSONB, and why row-level security can block its index |
|  | [8](lab08/summary.md) | Full-text search and search with typing errors |
| Triggers, connections and events | [9](lab09/summary.md) | Stock that reorders itself and logs every change, with triggers |
|  | [10](lab10/summary.md) | Many workers, few connections: pgxpool and PgBouncer |
|  | [11](lab11/summary.md) | Transactional outbox |
| Places, schemas and partitions | [12](lab12/summary.md) | Searching nearby places with PostGIS |
|  | [13](lab13/summary.md) | One schema and one role per tenant |
|  | [14](lab14/summary.md) | A table partitioned by month |
| Several servers | [15](lab15/summary.md) | Moving to a new server with logical replication |
|  | [16](lab16/summary.md) | One sales table over two PostgreSQL servers |
|  | [17](lab17/summary.md) | A saga over four databases |
| Vectors, coordination and failover | [18](lab18/summary.md) | Nearest neighbour search with pgvector |
|  | [19](lab19/summary.md) | A mutex for several processes with advisory locks |
|  | [20](lab20/summary.md) | Failover to a streaming replica behind PgBouncer |

Start with lab 1: it explains row-level security, which many other labs use. After that you can choose what interests
you.

## Requirements

- Windows 10 or 11
- [Go](https://go.dev/dl/) 1.25.2 or later
- [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/). It must be running before you start a lab.
- [PowerShell 7](https://learn.microsoft.com/powershell/scripting/install/install-powershell-on-windows). The command is
  `pwsh`; the older `powershell` does not run the labs.
- About 2 GB of free disk space for the images

You should be able to read simple Go code and simple SQL. You do not need to install PostgreSQL.

## Run a lab

```powershell
git clone https://github.com/Asura-Codes/go-postgres-explorations.git
cd go-postgres-explorations/lab01
./run.ps1
```

The script builds the program, starts the database, shows what happens and removes the containers. If a result is not as
expected, it stops with an error. The first run takes longer, because it downloads the database and the Go modules.

After an interrupted run, start the lab again: it begins with an empty database. `./clean.ps1` removes what is left.

The labs use PostgreSQL 16 and were tested on Windows 11 with Docker Desktop.

## Use Visual Studio Code

Open the folder of the repository and install the recommended extensions. *Terminal > Run Task* shows one task per lab,
for example `Lab 01: Run`.

To go through a program step by step:

1. Start the database: `docker compose up -d --wait` in the folder of the lab. Lab 20 has to run once before, because its
   script writes the configuration of PgBouncer.
2. Open the `main.go` of the program and click left of a line number to set a breakpoint.
3. Press F5 and enter the arguments of the program, for example `dept-list` in lab 1. `run.ps1` shows which ones exist.
   If a message says that `dlv` is not available, click *Install*, wait and press F5 again. `dlv` is the debugger for Go.
   The output appears in the *Debug Console*.
4. At the end, run `./clean.ps1`.

## Questions

**How do I look at the data myself?** In the folder of the lab, run `docker compose up -d --wait` and then
`docker compose exec <service> psql -U <user> -d <database>`. The three names are in `docker-compose.yml`. Some labs create
their tables in the program, so run it first. `./clean.ps1` removes everything again.

**A lab says "Port 5432 is in use".** Another lab or your own PostgreSQL server uses it. If you cannot stop the server,
change the left number in `docker-compose.yml`, for example `127.0.0.1:15432:5432`, and the port in the address of the
database. The address is in the Go code or in `run.ps1`.

**PowerShell says that `run.ps1` is not digitally signed.** This happens if you downloaded a ZIP file. Run
`Get-ChildItem -Recurse | Unblock-File` in the folder of the repository, or use `git clone`.

**How do I use this in my own project?** Take the idea, not the folder: a database user that does not own the tables, the
tenant set inside each transaction, your own passwords and migrations. The notes of each summary name what is missing.

**How do I remove everything?** Delete the folder. `docker image ls` shows the downloaded images, `docker image rm` removes
them.

## Learn with an AI teacher

Open the repository in a coding agent and write "teach me". [AGENTS.md](AGENTS.md) tells the agent to act as a teacher:
it asks what you expect, lets you run the lab, gives you an exercise and helps with hints instead of solutions.

`AGENTS.md` is an open format that many coding agents read. If yours does not, write "read AGENTS.md and teach me". An
agent can make mistakes; the output on your computer is what counts.

The labs work without an agent too.

## Good to know

- Most labs use port 5432. Run one lab at a time, and stop a PostgreSQL server that already runs on your computer.
- The databases accept connections only from your own computer.
- User names and passwords in this repository are examples.
- The labs show ideas and leave out what a real system needs. The notes of each summary name the limits.

## Licence

[MIT](LICENSE)
