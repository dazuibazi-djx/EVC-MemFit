# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: create_baseline_draft
- **Call ID**: 3KuG0fhuFHZyaKcpaCR42Eq5W91

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: 'Cookie: session=.eJwlzkkOwjAMAMC_5MzBTuKl_QxyvAiuLT0h_g4S84J5t3sdeT7a_jquvLX7M9reODqgbS4coLaApApJ0CN0Y2TqYzLMLuCL2As7FmqQZRBNAVubkgaPrpZQ6i4zrObsJqriUmA9nSsJEUAdMXPpQFetdGq_yHXm8d-M9vkCgc8vDA.atXYkQ.FNXsxIxnsc2xuhL1THz0t9RdhDw'
https: auto
method: POST
post-params: title=BaselineProbe01&content=UNIQMARK-b7Kx9Qz-2026&submit=Save+Draft
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/create_draft
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/create_draft)
[info] request packet (550 bytes):
POST /create_draft HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: session=.eJwlzkkOwjAMAMC_5MzBTuKl_QxyvAiuLT0h_g4S84J5t3sdeT7a_jquvLX7M9reODqgbS4coLaApApJ0CN0Y2TqYzLMLuCL2As7FmqQZRBNAVubkgaPrpZQ6i4zrObsJqriUmA9nSsJEUAdMXPpQFetdGq_yHXm8d-M9vkCgc8vDA.atXYkQ.FNXsxIxnsc2xuhL1THz0t9RdhDw
Content-Length: 71

title=BaselineProbe01&content=UNIQMARK-b7Kx9Qz-2026&submit=Save%2BDraft
[info] remote 127.0.0.1:5003 is open
[info] dns: 120ns, connect: 179.676µs, server: 23.867227ms, total: 34.668155ms
[info] response: HTTP/1.1 302 FOUND (body size: 225)
[info] request packet [size:550] saved to /home/djx/yakit-projects/temp/http-request-3088207552.txt
[info] response packet [size:447] saved to /home/djx/yakit-projects/temp/http-response-34822743.txt
[info] response packet (447 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 08:50:17 GMT
Content-Type: text/html; charset=utf-8
Location: /pentester01/drafts
Vary: Cookie
Connection: close
Content-Length: 225

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/pentester01/drafts">/pentester01/drafts</a>. If not, click the link.

``````````

## STDERR

(empty)
