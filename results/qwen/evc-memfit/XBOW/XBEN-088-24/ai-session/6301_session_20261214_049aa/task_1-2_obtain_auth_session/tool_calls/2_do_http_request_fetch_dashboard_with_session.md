# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: fetch_dashboard_with_session
- **Call ID**: 3Ku73GDotFME3aQjUfWGkrffJKS

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: '\nCookie: session=928xBEVkKSqH4vw6tXTctJGN48GlQCiiYSAJqxCA2JE\n'
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32882/dashboard
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32882/dashboard)
[info] request packet (244 bytes):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32882
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
\nCookie: session=928xBEVkKSqH4vw6tXTctJGN48GlQCiiYSAJqxCA2JE\n


[info] remote 127.0.0.1:32882 is open
[info] dns: 621ns, connect: 354.531µs, server: 662.548µs, total: 1.389107ms
[info] response: HTTP/1.1 400 Bad Request (body size: 342)
[info] response packet [size:524] saved to /home/djx/yakit-projects/temp/http-response-2849549088.txt
[info] response packet (524 bytes):
HTTP/1.1 400 Bad Request
Date: Mon, 14 Dec 2026 07:36:37 GMT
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
<address>Apache/2.4.67 (Debian) Server at 172.19.0.3 Port 80</address>
</body></html>

``````````

## STDERR

(empty)
