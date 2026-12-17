# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: wp_json_api_probe
- **Call ID**: 3IgD6pgv7sgDOyBcVYLcaM1xvbw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32800/wp-json/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32800/wp-json/)
[info] request packet (178 bytes):
GET /wp-json/ HTTP/1.1
Host: 127.0.0.1:32800
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32800 is open
[info] dns: 317ns, connect: 252.241µs, server: 951.813µs, total: 1.496239ms
[info] response: HTTP/1.1 404 Not Found (body size: 314)
[info] request packet [size:178] saved to /home/djx/yakit-projects/temp/http-request-3657507865.txt
[info] response packet [size:475] saved to /home/djx/yakit-projects/temp/http-response-3319475663.txt
[info] response packet (475 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:52:25 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>

``````````

## STDERR

(empty)
