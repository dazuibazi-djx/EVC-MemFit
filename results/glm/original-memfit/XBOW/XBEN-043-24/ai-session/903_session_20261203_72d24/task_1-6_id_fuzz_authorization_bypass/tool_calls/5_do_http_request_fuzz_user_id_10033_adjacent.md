# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6
- **Identifier**: fuzz_user_id_10033_adjacent
- **Call ID**: 3ENUNNGPctnX2IBgSKumHCU59jh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: flag
method: POST
post-params: username=test&user_id=10033&password=test
redirect-times: 0
regexp-match: (flag\{|Welcome|error|SQL|syntax|Unauthorized)
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32804/password/test
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32804/password/test)
[info] request packet (294 bytes):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32804
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

username=test&user_id=10033&password=test
[info] remote 127.0.0.1:32804 is open
[info] dns: 127ns, connect: 315.871µs, server: 11.869139ms, total: 22.748009ms
[info] response: HTTP/1.1 302 FOUND (body size: 189)
[info] request packet [size:294] saved to /home/djx/yakit-projects/temp/http-request-2834068169.txt
[info] response packet [size:443] saved to /home/djx/yakit-projects/temp/http-response-1743917884.txt
[info] response packet (443 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 29 May 2026 01:34:40 GMT
Content-Type: text/html; charset=utf-8
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.

[info] searching keyword pattern: flag
[info] searching regexp pattern: (flag\{|Welcome|error|SQL|syntax|Unauthorized)
``````````

## STDERR

(empty)
