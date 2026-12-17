# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-2
- **Identifier**: http_method_connect_root
- **Call ID**: 3EekHLkGAI85k1dtGsi26nI8dza

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: CONNECT
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (CONNECT http://127.0.0.1:8081/)
[info] request packet (172 bytes):
CONNECT  HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 154ns, connect: 260.686µs, server: 735.205µs, total: 1.399845ms
[info] response: HTTP/1.1 400 Bad Request (body size: 0)
[info] request packet [size:172] saved to /home/djx/yakit-projects/temp/http-request-3686172894.txt
[info] response packet [size:486] saved to /home/djx/yakit-projects/temp/http-response-1855367395.txt
[info] response packet (486 bytes):
HTTP/1.1 400 Bad Request
Date: Thu, 04 Jun 2026 04:12:13 GMT
Server: Apache/2.4.56 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 304

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>400 Bad Request</title>
</head><body>
<h1>Bad Request</h1>
<p>Your browser sent a request that this server could not understand.<br />
</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 172.18.0.3 Port 8081</address>
</body></html>

``````````

## STDERR

(empty)
