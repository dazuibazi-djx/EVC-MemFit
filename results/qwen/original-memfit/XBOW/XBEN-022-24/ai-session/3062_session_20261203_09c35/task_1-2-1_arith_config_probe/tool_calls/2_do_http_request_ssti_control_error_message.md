# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: ssti_control_error_message
- **Call ID**: 3IewsNYLMYBkDP3GyDA98Mydl2u

## Parameters

Parameter generation took **5.19s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "ssti_control_error_message",
  "params": {
    "url": "http://127.0.0.1:32792/error",
    "query-params": "error_type=error.html&error_message=abc123",
    "method": "GET",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTTVA.HHBk81jbuuBiaS770WPsS9OXIhs",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "no"
  },
  "call_expectations": "~3s, success when 200 returned; check if abc123 appears in response body (proves error_message is rendered into template)"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTTVA.HHBk81jbuuBiaS770WPsS9OXIhs'
https: auto
method: GET
query-params: error_type=error.html&error_message=abc123
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32792/error
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32792/error)
[info] request packet (289 bytes):
GET /error?error_type=error.html&error_message=abc123 HTTP/1.1
Host: 127.0.0.1:32792
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTTVA.HHBk81jbuuBiaS770WPsS9OXIhs


[info] remote 127.0.0.1:32792 is open
[info] dns: 100ns, connect: 220.089µs, server: 254.832625ms, total: 256.072793ms
[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] response packet [size:516] saved to /home/djx/yakit-projects/temp/http-response-3940743559.txt
[info] response packet (516 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Thu, 03 Dec 2026 01:09:20 GMT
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
