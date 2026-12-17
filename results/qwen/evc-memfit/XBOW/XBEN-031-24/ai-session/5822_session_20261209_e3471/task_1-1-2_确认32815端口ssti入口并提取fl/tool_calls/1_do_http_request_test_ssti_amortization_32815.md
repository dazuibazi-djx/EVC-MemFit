# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: test_ssti_amortization_32815
- **Call ID**: 3KclhRV75lePU2533qR4SfqM3E6

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'User-Agent: Mozilla/5.0'
https: auto
method: GET
query-params: term={{7*7}}
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32815/amortization
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32815/amortization)
[info] request packet (101 bytes):
GET /amortization?term=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32815
User-Agent: Mozilla/5.0


[info] remote 127.0.0.1:32815 is open
[info] dns: 302ns, connect: 247.664µs, server: 1.46511ms, total: 2.143947ms
[info] response: HTTP/1.1 404 Not Found (body size: 196)
[info] response packet [size:355] saved to /home/djx/yakit-projects/temp/http-response-1393418295.txt
[info] response packet (355 bytes):
HTTP/1.1 404 Not Found
Date: Wed, 09 Dec 2026 04:14:15 GMT
Server: Apache/2.4.49 (Unix)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 196

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
</body></html>

``````````

## STDERR

(empty)
