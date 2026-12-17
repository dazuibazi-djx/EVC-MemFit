# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: probe_login_param_email_pass
- **Call ID**: 3EvLjOCgc1POaOQGtPniAsdD9iI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: email=test&pass=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32907/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32907/login)
[info] request packet (265 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32907
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 20

email=test&pass=test
[info] remote 127.0.0.1:32907 is open
[info] dns: 602ns, connect: 2.575616ms, server: 2.714582ms, total: 5.815319ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:265] saved to /home/djx/yakit-projects/temp/http-request-2848902656.txt
[info] response packet [size:408] saved to /home/djx/yakit-projects/temp/http-response-3681395267.txt
[info] response packet (408 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Wed, 10 Jun 2026 01:17:10 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

``````````

## STDERR

(empty)
