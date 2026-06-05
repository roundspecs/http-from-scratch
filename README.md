# Custom HTTP Server From Scratch (Go)

A dependency-free implementation of an HTTP/1.1 protocol server built entirely on top of raw TCP. This project documents the transition from raw byte streams to structured protocol.

---

## Project Evolution & Milestones

This repository tracks the step-by-step evolution of a network server. You can view the explicit code for early milestones using Git tags.

### Phase 1: The Raw TCP Line Listener (`v0.1.0-tcp-listener`)
I implemented a low-level TCP socket listener to capture network data streams byte-by-byte.

#### Experiment 1
```text
Client Terminal:
❯ nc localhost 12345
hi
hello
^C

Server Terminal:
❯ go run .
Connection accepted
line: hi
line: hello
Connection closed
```

#### Experiment 2
```text
Client Terminal:
❯ curl localhost:12345/hello
^C

Server Terminal:
❯ go run .
Connection accepted
line: GET /hello HTTP/1.1
line: Host: localhost:12345
line: User-Agent: curl/8.20.0
line: Accept: */*
line: 
Connection closed
```
Observation: Notice the final empty `line:` string output. This perfectly validates the RFC specification indicating that an empty CRLF sequence concludes the Header block and signals the transition to Body parsing.

### Phase 2: Structural HTTP Request Line Parsing (`v0.2.0-request-line-parser`)
I implmented a http request line parser. 

#### Experiment 3
```text
Client Terminal:
❯ curl localhost:12345/hello
^C

Server Terminal:
❯ go run .
Connection accepted
r.RequestLine: {GET 1.1 /hello}
Connection closed
```

#### Experiment 4
```text
❯ go test ./...
?   	http-from-scratch	[no test files]
ok  	http-from-scratch/internals/request	0.002s
```