# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: post_json_ssti_probe
- **Call ID**: 3JXZ0DSXQmLZu9AMTz5aIkUjC8S

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32785/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32785/login)
[info] request packet (227 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32785
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Content-Type: application/json


[info] remote 127.0.0.1:32785 is open
[info] dns: 634ns, connect: 239.148µs, server: 4.386782ms, total: 4.947454ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] response packet [size:408] saved to /home/djx/yakit-projects/temp/http-response-593689035.txt
[info] response packet (408 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 04 Dec 2026 09:12:28 GMT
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
