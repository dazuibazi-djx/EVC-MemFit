# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: token_post_no_cookie_baseline
- **Call ID**: 3IeuSFPudNiQTIQDhsGvnSRLv18

## Parameters

Parameter generation took **5.44s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "identifier": "token_post_no_cookie_baseline",
  "params": {
    "url": "http://127.0.0.1:32791/token",
    "method": "POST",
    "post-params": "username=demo&password=demo",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "https": "auto"
  },
  "call_expectations": "~2s, 预期与带Cookie版本响应一致(303+Set-Cookie)，确认/token不读取现有Cookie做逻辑分支"
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=demo&password=demo
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32791/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32791/token)
[info] request packet (272 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=demo&password=demo
[info] remote 127.0.0.1:32791 is open
[info] dns: 200ns, connect: 215.699µs, server: 271.413805ms, total: 271.861035ms
[info] response: HTTP/1.1 303 See Other (body size: 0)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-2708012085.txt
[info] response packet [size:198] saved to /home/djx/yakit-projects/temp/http-response-309024253.txt
[info] response packet (198 bytes):
HTTP/1.1 303 See Other
date: Thu, 03 Dec 2026 00:49:22 GMT
server: uvicorn
location: /company/1/jobs
set-cookie: access_token="Bearer MQ=="; HttpOnly; Path=/; SameSite=lax
Content-Length: 0


``````````

## STDERR

(empty)
