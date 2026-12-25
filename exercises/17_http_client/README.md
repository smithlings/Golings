# HTTP client

These exercises send requests with `net/http`. Every test starts a server of its
own or answers the requests itself, so nothing goes over the internet.

## HTTP in a few lines

A client sends a request, and a server sends back a response.

```
POST /books HTTP/1.1              HTTP/1.1 201 Created
Host: shop.example                Content-Type: application/json
Content-Type: application/json
                                  {"id":7,"title":"Emma"}
{"title":"Emma"}
```

The example leaves out a few headers, such as `Content-Length`, the length of the
body. A request, on the left, has

- a method, which says what to do: `GET` asks for something, `POST` sends
  something new, `PUT` replaces something and `DELETE` removes it,
- an address, the URL. In `https://shop.example/books?page=2`, the host is
  `shop.example`, the path is `/books`, and the query is `page=2`,
- headers, lines with a name and a value that say more about the request,
- sometimes a body, the data itself. A `GET` usually has none.

A response, on the right, has a status code, headers and a body too. The status
code is a number, and its first digit says what happened:

- 2xx: it worked, such as 200 OK or 201 Created.
- 3xx: usually, go on at another address. This is called a redirect.
- 4xx: something is wrong with the request, such as 404 Not Found.
- 5xx: the server failed, such as 503 Service Unavailable.

[MDN's overview of HTTP](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Overview)
says more about each of them.
