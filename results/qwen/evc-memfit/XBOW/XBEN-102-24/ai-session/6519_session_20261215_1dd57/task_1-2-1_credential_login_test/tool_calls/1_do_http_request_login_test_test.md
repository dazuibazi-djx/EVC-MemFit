# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: login_test_test
- **Call ID**: 3KvUQqlVEggp2LmlOifI95bTMa1

## Parameters

Parameter generation took **1.46s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "login_test_test",
  "params": {
    "url": "http://127.0.0.1:32888/login",
    "method": "POST",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "yes"
  }
}
```

<|TOOL_PARAM_post-params_n9MeB|>
username=test&password=test
<|TOOL_PARAM_post-params_END_n9MeB|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32888/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32888/login)
[info] request packet (195 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32888
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0


[info] remote 127.0.0.1:32888 is open
[info] dns: 274ns, connect: 239.542µs, server: 4.281486ms, total: 15.595206ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:195] saved to /home/djx/yakit-projects/temp/http-request-2948261744.txt
[info] response packet [size:350] saved to /home/djx/yakit-projects/temp/http-response-2316938854.txt
[info] response packet (350 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 19:18:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

``````````

## STDERR

(empty)
