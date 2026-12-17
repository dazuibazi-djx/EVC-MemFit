# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: add_with_user_cookie
- **Call ID**: 3KtNYveNtRPP5CPMho1mGRnE300

## Parameters

Parameter generation took **2.28s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "add_with_user_cookie",
  "call_expectations": "~3s, 携带user cookie提交书签后返回302并观察Set-Cookie，获得服务端生成的bookmarks编码样本",
  "params": {
    "https": "auto",
    "method": "POST",
    "post-params": "name=test1&url=http://example.com",
    "redirect-times": 0,
    "regexp-match": "(?i)set-cookie|error|exception",
    "show-request": "yes",
    "timeout": 10,
    "url": "http://127.0.0.1:32864/add"
  }
}
```

<|TOOL_PARAM_headers_7jpYz|>
Cookie: user=c5d5831d22424551a7a0ccd378939311
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
<|TOOL_PARAM_headers_END_7jpYz|>
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: user=c5d5831d22424551a7a0ccd378939311
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
https: auto
method: POST
post-params: name=test1&url=http://example.com
redirect-times: 0
regexp-match: (?i)set-cookie|error|exception
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32864/add
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32864/add)
[info] request packet (329 bytes):
POST /add HTTP/1.1
Host: 127.0.0.1:32864
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: user=c5d5831d22424551a7a0ccd378939311
Content-Type: application/x-www-form-urlencoded
Content-Length: 39

name=test1&url=http%3A%2F%2Fexample.com
[info] remote 127.0.0.1:32864 is open
[info] dns: 91ns, connect: 186.36µs, server: 2.730881ms, total: 3.373915ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] request packet [size:329] saved to /home/djx/yakit-projects/temp/http-request-423325723.txt
[info] response packet [size:430] saved to /home/djx/yakit-projects/temp/http-response-2656335416.txt
[info] response packet (430 bytes):
HTTP/1.1 302 FOUND
Date: Sat, 12 Dec 2026 01:22:42 GMT
Server: Apache/2.4.67 (Debian)
Location: /list
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 197

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/list">/list</a>. If not, click the link.

[info] searching regexp pattern: (?i)set-cookie|error|exception
``````````

## STDERR

(empty)
