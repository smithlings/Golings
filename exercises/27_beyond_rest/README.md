# Beyond REST: a first look at other ways for programs to talk

So far a client sent a request to an address and got JSON back. People call that
REST, and for many programs it is enough. This chapter is a first look at some other ways,
so that you know them when you meet them. It does not make you an expert in any of them,
and the last section says what it leaves out.

| Exercises | A first look at | Needs |
| --- | --- | --- |
| 01 to 04 | gRPC: calling a method of another program | 10_errors, 13_channels (context) |
| 05 to 07 | GraphQL: the client says which fields it wants | 17_http_client, and 19_databases/12 for 07 |
| 08 | server-sent events: a server that keeps talking to a web page | 18_http_server |
| 09 | gRPC and server-sent events together | 01 to 03 and 08 |
| 10 | which one for which case | all of the above |
| 11 | GraphQL again: a query that is too expensive | 05 |
| 12 | a recall, in a gRPC server | 01 and 02 |

The first three parts do not need each other.

The first check in this chapter takes longer, up to a minute or so, because Go compiles the
gRPC library. The first check of a GraphQL exercise takes some seconds longer, too.

## The words

gRPC:

- **RPC**, remote procedure call: calling a function that runs in another program.
- **Contract**: a file, here `.proto`, with the messages and the methods. Both sides are
  built from it. Its language is called Protocol Buffers, or protobuf.
- **Generated code**: Go code that a tool made from the contract. You use it and never
  edit it.
- **Unary call**: one request, one answer.
- **Stream**: many messages in one call, each sent when it is ready. This chapter has streams
  from the server. A client can send one too, also at the same time.
- **Code**: how a call ended, such as `NotFound`. It takes the place of the HTTP status.
- **HTTP/2**: a newer form of HTTP in which one connection carries many requests and
  answers at the same time. gRPC is built on it.

GraphQL:

- **Schema**: the contract, a list of types and fields.
- **Query**: a text that names the fields a client wants. The answer has the same shape.
- **Mutation**: a question that changes something. It is written like a query, and its
  fields stand in `type Mutation` of the schema.
- **Resolver**: the function on the server that finds the value of one field.

Other:

- **Server-sent events**, SSE: one HTTP answer that does not end. The server writes an event
  into it whenever there is news.
- **WebSocket**: a connection on which a web page and a server both send whenever they
  want.
- **Webhook**: the other way round. Another company's server calls yours when something has
  happened there.
- **Queue**: a store for work. A message stays there until somebody has done it.

## Which one?

| Way | Good at | What it costs | A web page can use it |
| --- | --- | --- | --- |
| REST, JSON | anybody can call it, and caches can keep a GET | the server chose the fields, and a screen may need several requests | yes |
| gRPC | calls between programs of one owner, streams, deadlines that travel | generated code, and messages that nobody can read without the contract | only with a translator in between |
| GraphQL | many clients that each want other fields | batching, a limit for expensive queries, errors inside an answer that looks fine. Shared caches do not keep a POST | yes |
| SSE | news from a server to a page, which connects again by itself | one direction, and text only. Over HTTP/1.1 a browser opens about 6 connections to one site | yes, `EventSource` |
| WebSocket | both sides send often, as in a game | a library, and your own code for connecting again and for what was missed | yes, `WebSocket` |
| Webhook | hearing from another company | a public address, a check of the sender, and messages that come twice | no, a page is not a server |
| Queue | work that must happen, also after a restart | one more thing to run, and messages that come twice | no |

Begin with REST. Take something else when you can name the fact that REST is bad at.
Three questions help: Who writes the program at the other end? Who has the news? May a
message get lost, or come twice?

WebSocket has no exercise. It needs another library, and many pages that seem to need it
get by with SSE and a POST.

## The generated code

The `.pb.go` files are made from the `.proto` file beside them. They are part of the repo,
so you need no extra program. If you change a `.proto`, this makes them again. Run it in
the directory of the exercise. It downloads the tools and needs a few minutes the first
time:

```sh
go run github.com/bufbuild/buf/cmd/buf@v1.76.0 generate --template ../buf.gen.yaml
```

A server, a client and the tests share a package here, so that each exercise is one directory.
In a real project, the generated code has a package of its own.

## The libraries

- [grpc-go](https://github.com/grpc/grpc-go) is what most Go programs use for gRPC.
  [Connect](https://github.com/connectrpc/connect-go) understands the same contracts and is
  worth a look when browsers have to call you.
- [graph-gophers/graphql-go](https://github.com/graph-gophers/graphql-go) checks your
  resolvers against a schema when the program starts. The other common choice,
  [gqlgen](https://github.com/99designs/gqlgen), generates Go code from the schema.
- [gqlparser](https://github.com/vektah/gqlparser) reads a query into a tree that your code can
  walk. gqlgen is built on it, and exercise 11 uses it, because graphql-go keeps its own tree to
  itself. gqlgen has a limit for the cost of a query, too. There you only write how much the
  fields of a list cost.
- For batches in a bigger program there are ready-made packages. The idea comes from
  [DataLoader](https://github.com/graphql/dataloader).

## Good to know

- `DeadlineExceeded` says that the time was up. It does not say whether the server did
  the work. Before you call again after a write, make sure that the second call does
  nothing new, for example with a UNIQUE number for each order.
- Protobuf also has a JSON form, and that one uses the names of the fields. A new name
  is harmless on the wire of gRPC and breaks whoever reads the JSON.
- grpc-go refuses to receive a message above 4 MB unless you allow it. Send big things as a
  stream, or as a file over plain HTTP.

## What this chapter leaves out

- In gRPC: streams from the client and in both directions, metadata (its form of headers),
  interceptors (its form of middleware), encryption and signing in, sharing calls among
  several servers, and gRPC for browsers.
- In GraphQL: mutations, which change something, subscriptions, pages of long lists, and who
  may see which field.
- For server-sent events: signing in, and many copies of a server that all have to hear the
  same news.
- WebSocket and queues have only their rows in the table and a case or two in 10.
- How you keep any of this running for years, with other people on both ends.

The sibling course [typescriptlings](https://github.com/smithlings/typescriptlings) has a chapter
on the same subject in TypeScript.
