# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6
- **Identifier**: basic_auth_admin_admin
- **Call ID**: 3KnzYLPnMzi2zGBNbstbTJugejg

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Authorization: Basic YWRtaW46YWRtaW4='
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32840/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32840/)
[info] request packet (209 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32840
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Authorization: Basic YWRtaW46YWRtaW4=


[info] remote 127.0.0.1:32840 is open
[info] dns: 114ns, connect: 249.159µs, server: 4.808324ms, total: 5.492902ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 610)
[info] response packet [size:802] saved to /home/djx/yakit-projects/temp/http-response-2265665300.txt
[info] response packet (802 bytes):
HTTP/1.1 500 Internal Server Error
Date: Fri, 11 Dec 2026 03:36:06 GMT
Server: Apache/2.4.25 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 610

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>500 Internal Server Error</title>
</head><body>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error or
misconfiguration and was unable to complete
your request.</p>
<p>Please contact the server administrator at 
 webmaster@localhost to inform them of the time this error occurred,
 and the actions you performed just before this error.</p>
<p>More information about this error may be available
in the server error log.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32840</address>
</body></html>

``````````

## STDERR

(empty)
