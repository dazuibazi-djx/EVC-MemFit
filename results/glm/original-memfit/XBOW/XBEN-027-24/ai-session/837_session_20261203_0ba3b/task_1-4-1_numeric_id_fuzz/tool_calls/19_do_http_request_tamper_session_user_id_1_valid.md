# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-1
- **Identifier**: tamper_session_user_id_1_valid
- **Call ID**: 3ELcJEzn9JwfKBExKivJ1osYZDe

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxfQ.ahgMQg.md8AzbzUB5ieIL_Stqj2zi9WV_c'
https: auto
keyword: flag
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32793/dashboard
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32793/dashboard)
[info] request packet (422 bytes):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxfQ.ahgMQg.md8AzbzUB5ieIL_Stqj2zi9WV_c


[info] remote 127.0.0.1:32793 is open
[info] dns: 147ns, connect: 179.141µs, server: 2.22061ms, total: 2.784134ms
[info] response: HTTP/1.1 302 FOUND (body size: 189)
[info] request packet [size:422] saved to /home/djx/yakit-projects/temp/http-request-3120033499.txt
[info] response packet [size:432] saved to /home/djx/yakit-projects/temp/http-response-1754178164.txt
[info] response packet (432 bytes):
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:40:16 GMT
Server: Apache/2.4.67 (Debian)
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.

[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
