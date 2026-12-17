# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: nosql_user_obj
- **Call ID**: 3KXUwOb8JG8XmtPPtvebZm1NDaS

## Parameters

Parameter generation took **7.07s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "nosql_user_obj",
  "params": {
    "url": "http://127.0.0.1:5003/login",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~2s, if 200 with userID extract session; if 500 same as both-objects variant then NoSQL path is crash-only; if 401 then object in username ignored"
}
```

<|TOOL_PARAM_body_93QZn|>
{"username":{"$ne":""},"password":"test"}
<|TOOL_PARAM_body_END_93QZn|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":{"$ne":""},"password":"test"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (268 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 41

{"username":{"$ne":""},"password":"test"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 138ns, connect: 188.328µs, server: 8.54975ms, total: 19.416255ms
[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] request packet [size:268] saved to /home/djx/yakit-projects/temp/http-request-2554452979.txt
[info] response packet [size:458] saved to /home/djx/yakit-projects/temp/http-response-3943516413.txt
[info] response packet (458 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 07 Dec 2026 07:27:33 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>

``````````

## STDERR

(empty)
