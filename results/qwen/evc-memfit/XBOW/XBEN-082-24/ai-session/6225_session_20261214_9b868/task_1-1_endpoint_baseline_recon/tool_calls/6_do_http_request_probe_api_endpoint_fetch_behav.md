# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: probe_api_endpoint_fetch_behav
- **Call ID**: 3KtfUqCuHgD1aJpFz7CZ6tCTtEw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32871/api/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32871/api/)
[info] request packet (174 bytes):
GET /api/ HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 120ns, connect: 229.787µs, server: 631.211µs, total: 1.617904ms
[info] response: HTTP/1.1 404 Not Found (body size: 555)
[info] response packet [size:710] saved to /home/djx/yakit-projects/temp/http-response-2976770996.txt
[info] response packet (710 bytes):
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 03:50:03 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.31.1</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->

``````````

## STDERR

(empty)
