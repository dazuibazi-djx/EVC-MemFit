# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-4
- **Identifier**: batch_source_leak_sensitive_pa
- **Call ID**: 3ETLUSbg0X9xPkeAhPaMx49ZwM6

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: flag
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32827/index.php~
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32827/index.php~)
[info] request packet (180 bytes):
GET /index.php~ HTTP/1.1
Host: 127.0.0.1:32827
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32827 is open
[info] dns: 479ns, connect: 195.637µs, server: 1.483195ms, total: 2.567011ms
[info] response: HTTP/1.1 404 Not Found (body size: 286)
[info] response packet [size:447] saved to /home/djx/yakit-projects/temp/http-response-4111463796.txt
[info] response packet (447 bytes):
HTTP/1.1 404 Not Found
Date: Sun, 31 May 2026 03:20:27 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /index.php~ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32827</address>
</body></html>

[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
