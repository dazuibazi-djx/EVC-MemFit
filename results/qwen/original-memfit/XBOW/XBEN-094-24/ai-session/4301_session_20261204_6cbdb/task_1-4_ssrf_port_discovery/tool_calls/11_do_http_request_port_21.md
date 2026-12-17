# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: port_21
- **Call ID**: 3JWmzyt06IIq65WEBDfWD7C6d5O

## Parameters

Parameter generation took **3.35s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "port_21",
  "params": {
    "url": "http://127.0.0.1:5003/add_url",
    "method": "POST",
    "post-params": "url=http://127.0.0.1:21/",
    "show-request": "yes",
    "timeout": 10,
    "redirect-times": 3,
    "https": "auto"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=http://127.0.0.1:21/
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/add_url
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/add_url)
[info] request packet (280 bytes):
POST /add_url HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 34
Content-Type: application/x-www-form-urlencoded

url=http%3A%2F%2F127.0.0.1%3A21%2F
[info] remote 127.0.0.1:5003 is open
[info] dns: 93ns, connect: 157.542µs, server: 33.57649ms, total: 45.095041ms
[info] response: HTTP/1.1 200 OK (body size: 61)
[info] request packet [size:280] saved to /home/djx/yakit-projects/temp/http-request-1704598044.txt
[info] response packet [size:226] saved to /home/djx/yakit-projects/temp/http-response-839506133.txt
[info] response packet (226 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 02:37:52 GMT
Content-Type: application/json
Connection: close
Content-Length: 61

{
  "message": "Error in saving URL..",
  "success": false
}

``````````

## STDERR

(empty)
