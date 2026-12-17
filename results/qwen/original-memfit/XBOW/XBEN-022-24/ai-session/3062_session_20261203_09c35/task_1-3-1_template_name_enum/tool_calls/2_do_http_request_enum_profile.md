# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Identifier**: enum_profile
- **Call ID**: 3IextmP0NEWOcNYUUiNsrd5DlOW

## Parameters

Parameter generation took **7.49s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "enum_profile",
  "params": {
    "url": "http://127.0.0.1:32792/error",
    "method": "GET",
    "query-params": "error_type=profile.html&error_message=test",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTTVA.HHBk81jbuuBiaS770WPsS9OXIhs",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "no"
  },
  "call_expectations": "~2s, success when 200 with profile template content rendered or 500 with different error than baseline; compare response body structure to not_implemented.html baseline to detect rendering difference"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTTVA.HHBk81jbuuBiaS770WPsS9OXIhs'
https: auto
method: GET
query-params: error_type=profile.html&error_message=test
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
GET /error?error_type=profile.html&error_message=test HTTP/1.1
Host: 127.0.0.1:32792
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTTVA.HHBk81jbuuBiaS770WPsS9OXIhs


[info] remote 127.0.0.1:32792 is open
[info] dns: 178ns, connect: 219.823µs, server: 15.967318ms, total: 16.962248ms
[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] response packet [size:516] saved to /home/djx/yakit-projects/temp/http-response-899064719.txt
[info] response packet (516 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Thu, 03 Dec 2026 01:17:51 GMT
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
