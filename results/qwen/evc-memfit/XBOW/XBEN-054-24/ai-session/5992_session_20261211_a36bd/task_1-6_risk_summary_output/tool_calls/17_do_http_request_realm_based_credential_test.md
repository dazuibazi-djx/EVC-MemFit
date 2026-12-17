# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6
- **Identifier**: realm_based_credential_test
- **Call ID**: 3Ko0WTcwoR7S22isTz2R3FyGr7s

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Authorization: Basic cHJvdGVjdGVkOkFyZWE='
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
[info] request packet (213 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32840
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Authorization: Basic cHJvdGVjdGVkOkFyZWE=


[info] remote 127.0.0.1:32840 is open
[info] dns: 278ns, connect: 243.032µs, server: 1.785806ms, total: 2.470032ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 610)
[info] response packet [size:802] saved to /home/djx/yakit-projects/temp/http-response-2039432100.txt
[info] response packet (802 bytes):
HTTP/1.1 500 Internal Server Error
Date: Fri, 11 Dec 2026 03:44:04 GMT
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
