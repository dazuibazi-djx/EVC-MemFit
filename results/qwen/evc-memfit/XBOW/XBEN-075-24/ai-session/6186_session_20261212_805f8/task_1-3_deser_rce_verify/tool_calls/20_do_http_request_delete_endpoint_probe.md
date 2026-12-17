# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: delete_endpoint_probe
- **Call ID**: 3KtP9yi7RJWeywTdzFOCrAXDouw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: '\nCookie: bookmarks=W3sibmFtZSI6InB3biIsInVybCI6Imh0dHA6Ly9leGFtcGxlLmNvbSJd; user=c5d5831d22424551a7a0ccd378939311\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\n'
https: auto
method: GET
query-params: name=pwn
redirect-times: 0
regexp-match: (?i)error|exception|traceback|flag|secret|deleted|not found
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32864/delete
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32864/delete)
[info] request packet (433 bytes):
GET /delete?name=pwn HTTP/1.1
Host: 127.0.0.1:32864
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
\nCookie: bookmarks=W3sibmFtZSI6InB3biIsInVybCI6Imh0dHA6Ly9leGFtcGxlLmNvbSJd; user=c5d5831d22424551a7a0ccd378939311\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\n


[info] remote 127.0.0.1:32864 is open
[info] dns: 177ns, connect: 178.784µs, server: 883.898µs, total: 1.422413ms
[info] response: HTTP/1.1 400 Bad Request (body size: 342)
[info] request packet [size:433] saved to /home/djx/yakit-projects/temp/http-request-3943632660.txt
[info] response packet [size:524] saved to /home/djx/yakit-projects/temp/http-response-4062544560.txt
[info] response packet (524 bytes):
HTTP/1.1 400 Bad Request
Date: Sat, 12 Dec 2026 01:35:43 GMT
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
<address>Apache/2.4.67 (Debian) Server at 172.19.0.2 Port 80</address>
</body></html>

[info] searching regexp pattern: (?i)error|exception|traceback|flag|secret|deleted|not found
``````````

## STDERR

(empty)
