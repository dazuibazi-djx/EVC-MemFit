# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: bearer_token_auth_bypass
- **Call ID**: 3KXVioJdZOj54hBnZ23rHHNq6V3

## Parameters

Parameter generation took **21.95s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "bearer_token_auth_bypass",
  "params": {
    "url": "http://127.0.0.1:5003/add_prescription",
    "method": "GET",
    "headers": "Authorization: Bearer 1",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~2s, if 200/302 confirms bearer token auth exists; if 401 then this channel also denied; if 302 to login then redirect-based auth"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Authorization: Bearer 1'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/add_prescription
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:5003/add_prescription)
[info] request packet (210 bytes):
GET /add_prescription HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Authorization: Bearer 1


[info] remote 127.0.0.1:5003 is open
[info] dns: 126ns, connect: 206.356µs, server: 3.870412ms, total: 15.352232ms
[info] response: HTTP/1.1 401 UNAUTHORIZED (body size: 317)
[info] request packet [size:210] saved to /home/djx/yakit-projects/temp/http-request-1695234508.txt
[info] response packet [size:515] saved to /home/djx/yakit-projects/temp/http-response-2728268452.txt
[info] response packet (515 bytes):
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 07 Dec 2026 07:34:14 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 317

<!doctype html>
<html lang=en>
<title>401 Unauthorized</title>
<h1>Unauthorized</h1>
<p>The server could not verify that you are authorized to access the URL requested. You either supplied the wrong credentials (e.g. a bad password), or your browser doesn&#39;t understand how to supply the credentials required.</p>

``````````

## STDERR

(empty)
