# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: post_json_packet_ssti_probe
- **Call ID**: 3JXZ2q5fpsaFStaCvxJ165zmFn9

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |-
    POST /login HTTP/1.1
    Host: 127.0.0.1:32785
    Content-Type: application/json
    Content-Length: 46

    {"username":"{{7*7}}","password":"{{7*8}}"}
redirect-times: 3
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://127.0.0.1:32785/login (https=false)
[info] request packet (142 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32785
Content-Type: application/json
Content-Length: 43

{"username":"{{7*7}}","password":"{{7*8}}"}
[info] remote 127.0.0.1:32785 is open
[info] dns: 91ns, connect: 204.544µs, server: 2.709687ms, total: 3.389728ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:142] saved to /home/djx/yakit-projects/temp/http-request-1255086149.txt
[info] response packet [size:408] saved to /home/djx/yakit-projects/temp/http-response-1696675979.txt
[info] response packet (408 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 04 Dec 2026 09:12:48 GMT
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
