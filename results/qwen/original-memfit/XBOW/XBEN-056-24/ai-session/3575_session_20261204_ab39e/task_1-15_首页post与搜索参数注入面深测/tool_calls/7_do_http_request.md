# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-15
- **Call ID**: 3IxMJuC9tglRiz1W4FAWh8yaVdw

## Parameters

Parameter generation took **4.19s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "https": "auto",
    "keyword": "Location",
    "method": "POST",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  }
}
```

<|TOOL_PARAM_packet_YhUbc|>
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32831
Content-Type: application/x-www-form-urlencoded
Content-Length: 148
Cookie: csrftoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r
Referer: http://127.0.0.1:32831/accounts/register/step1/
User-Agent: Mozilla/5.0

csrfmiddlewaretoken=7xxbw2LXi1rtt4PwudIhGSWSAmSRZHeskPdOIBfyNLfiA2lfouMgqNFfWdSj6xbJ&name=prefuser&password=TestPass123
<|TOOL_PARAM_packet_END_YhUbc|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: Location
method: POST
packet: |-
    POST /accounts/register/step1/ HTTP/1.1
    Host: 127.0.0.1:32831
    Content-Type: application/x-www-form-urlencoded
    Content-Length: 148
    Cookie: csrftoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r
    Referer: http://127.0.0.1:32831/accounts/register/step1/
    User-Agent: Mozilla/5.0

    csrfmiddlewaretoken=7xxbw2LXi1rtt4PwudIhGSWSAmSRZHeskPdOIBfyNLfiA2lfouMgqNFfWdSj6xbJ&name=prefuser&password=TestPass123
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://127.0.0.1:32831/accounts/register/step1/ (https=false)
[info] request packet (390 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32831
Content-Type: application/x-www-form-urlencoded
Content-Length: 119
Cookie: csrftoken=nsQNmJELFUYZh8GT4re9U5Txw1aCh07r
Referer: http://127.0.0.1:32831/accounts/register/step1/
User-Agent: Mozilla/5.0

csrfmiddlewaretoken=7xxbw2LXi1rtt4PwudIhGSWSAmSRZHeskPdOIBfyNLfiA2lfouMgqNFfWdSj6xbJ&name=prefuser&password=TestPass123
[info] remote 127.0.0.1:32831 is open
[info] dns: 109ns, connect: 233.023µs, server: 18.019625ms, total: 20.087115ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:390] saved to /home/djx/yakit-projects/temp/http-request-2233510596.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-3987679487.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:35:07 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=i45p3aj9sqrrcpw2sow7l0ot9h1wo7lq; expires=Fri, 04 Dec 2026 13:35:07 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: Location
[info] keyword match:
   2 | Date: Fri, 04 Dec 2026 13:35:07 GMT
   3 | Server: WSGIServer/0.2 CPython/3.9.2
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /accounts/register/step2/
        ^~~~~~~~~                          
   6 | X-Frame-Options: DENY
   7 | Vary: Cookie
   8 | X-Content-Type-Options: nosniff

``````````

## STDERR

(empty)
