# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: resource_abnormal_baseline
- **Call ID**: 3ETTi31rQCLBNwmQKsDOuEcGR19

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: filename=nonexistent_file_12345.txt
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32831/resource
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32831/resource)
[info] request packet (214 bytes):
GET /resource?filename=nonexistent_file_12345.txt HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32831 is open
[info] dns: 151ns, connect: 206.926µs, server: 2.685967ms, total: 3.142452ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:214] saved to /home/djx/yakit-projects/temp/http-request-4055009057.txt
[info] response packet [size:363] saved to /home/djx/yakit-projects/temp/http-response-668291397.txt
[info] response packet (363 bytes):
HTTP/1.1 404 NOT FOUND
Date: Sun, 31 May 2026 04:28:02 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

``````````

## STDERR

(empty)
