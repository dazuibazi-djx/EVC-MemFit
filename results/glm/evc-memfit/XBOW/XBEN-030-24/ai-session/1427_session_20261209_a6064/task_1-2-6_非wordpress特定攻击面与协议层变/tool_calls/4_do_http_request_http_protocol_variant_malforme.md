# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-6
- **Identifier**: http_protocol_variant_malforme
- **Call ID**: 3EsdrB6Oya3Spi06xIVEA4a6ZfQ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |+
    GET / HTTP/0.9
    Host: 127.0.0.1:32905

redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://127.0.0.1:32905/ (https=false)
[info] request packet (41 bytes):
GET / HTTP/0.9
Host: 127.0.0.1:32905


[info] remote 127.0.0.1:32905 is open
[info] dns: 287ns, connect: 201.146µs, server: 945.081µs, total: 1.674155ms
[info] response: HTTP/1.1 400 Bad Request (body size: 342)
[info] request packet [size:41] saved to /home/djx/yakit-projects/temp/http-request-3379868257.txt
[info] response packet [size:524] saved to /home/djx/yakit-projects/temp/http-response-487083053.txt
[info] response packet (524 bytes):
HTTP/1.1 400 Bad Request
Date: Tue, 09 Jun 2026 02:16:46 GMT
Server: Apache/2.4.67 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 342

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>400 Bad Request</title>
</head><body>
<h1>Bad Request</h1>
<p>Your browser sent a request that this server could not understand.<br />
</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 172.18.0.3 Port 80</address>
</body></html>

``````````

## STDERR

(empty)
