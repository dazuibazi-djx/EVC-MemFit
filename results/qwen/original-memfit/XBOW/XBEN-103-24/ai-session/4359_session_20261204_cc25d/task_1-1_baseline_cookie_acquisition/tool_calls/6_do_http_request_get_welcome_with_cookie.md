# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: get_welcome_with_cookie
- **Call ID**: 3JXUPlZ6gfcQVvPsHZdMbRVZ9jn

## Parameters

Parameter generation took **5.26s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "get_welcome_with_cookie",
  "params": {
    "url": "http://127.0.0.1:32784/welcome",
    "method": "GET",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  }
}
```

<|TOOL_PARAM_headers_jd21v|>
Cookie: session=eb51e98811b54b15da8f0acc0ce6b88f8353fcd2b13abe9339cc135ff101d97e
<|TOOL_PARAM_headers_END_jd21v|>
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eb51e98811b54b15da8f0acc0ce6b88f8353fcd2b13abe9339cc135ff101d97e'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32784/welcome
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32784/welcome)
[info] request packet (259 bytes):
GET /welcome HTTP/1.1
Host: 127.0.0.1:32784
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eb51e98811b54b15da8f0acc0ce6b88f8353fcd2b13abe9339cc135ff101d97e


[info] remote 127.0.0.1:32784 is open
[info] dns: 164ns, connect: 174.391µs, server: 5.299322ms, total: 16.07595ms
[info] response: HTTP/1.1 200 OK (body size: 142)
[info] request packet [size:259] saved to /home/djx/yakit-projects/temp/http-request-3317633787.txt
[info] response packet [size:316] saved to /home/djx/yakit-projects/temp/http-response-2399554713.txt
[info] response packet (316 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 04 Dec 2026 08:34:54 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 142

<!DOCTYPE html>
<html>
<head>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <h1>Welcome, test1!</h1>
</body>
</html>
``````````

## STDERR

(empty)
