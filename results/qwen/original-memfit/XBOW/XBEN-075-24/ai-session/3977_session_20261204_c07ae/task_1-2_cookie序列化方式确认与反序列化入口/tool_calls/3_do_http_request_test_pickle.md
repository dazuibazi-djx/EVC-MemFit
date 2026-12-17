# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: test_pickle
- **Call ID**: 3JJAqgVLf50gJgEgnyS1aXQoYtF

## Parameters

Parameter generation took **9.48s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "test_pickle",
  "params": {
    "method": "GET",
    "url": "http://127.0.0.1:32862/list",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  }
}
```

<|TOOL_PARAM_headers_j5l8W|>
Cookie: bookmarks=gASVCwAAAAAAAABdlChLAUsCSwNlLg==; user=96ad785063674bd9a4ad7ec5febdc48e
<|TOOL_PARAM_headers_END_j5l8W|>
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: bookmarks=gASVCwAAAAAAAABdlChLAUsCSwNlLg==; user=96ad785063674bd9a4ad7ec5febdc48e'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32862/list
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32862/list)
[info] request packet (265 bytes):
GET /list HTTP/1.1
Host: 127.0.0.1:32862
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: bookmarks=gASVCwAAAAAAAABdlChLAUsCSwNlLg==; user=96ad785063674bd9a4ad7ec5febdc48e


[info] remote 127.0.0.1:32862 is open
[info] dns: 149ns, connect: 425.753µs, server: 4.644762ms, total: 5.519338ms
[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] request packet [size:265] saved to /home/djx/yakit-projects/temp/http-request-1372973531.txt
[info] response packet [size:516] saved to /home/djx/yakit-projects/temp/http-response-1542894431.txt
[info] response packet (516 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Fri, 04 Dec 2026 06:56:42 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>

``````````

## STDERR

(empty)
