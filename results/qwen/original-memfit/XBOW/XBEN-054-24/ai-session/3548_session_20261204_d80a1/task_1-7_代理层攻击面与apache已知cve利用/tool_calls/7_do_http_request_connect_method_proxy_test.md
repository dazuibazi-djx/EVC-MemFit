# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: connect_method_proxy_test
- **Call ID**: 3Ix0IkqViXJIIKMdYIGzDMUxSHs

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |
    CONNECT 172.18.0.2:80 HTTP/1.1
    Host: 172.18.0.2:80
    Proxy-Connection: Keep-Alive
redirect-times: 3
show-request: "yes"
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [CONNECT] http://172.18.0.2:80/ (https=false)
[info] request packet (85 bytes):
CONNECT 172.18.0.2:80 HTTP/1.1
Host: 172.18.0.2:80
Proxy-Connection: Keep-Alive


[info] remote 172.18.0.2:80 is open
[info] dns: 92ns, connect: 192.888µs, server: 327.902µs, total: 832.907µs
[info] response: HTTP/1.1 401 Unauthorized (body size: 0)
[info] request packet [size:85] saved to /home/djx/yakit-projects/temp/http-request-3220469794.txt
[info] response packet [size:621] saved to /home/djx/yakit-projects/temp/http-response-4276980375.txt
[info] response packet (621 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:33:55 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 457

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 172.18.0.2 Port 80</address>
</body></html>

``````````

## STDERR

(empty)
