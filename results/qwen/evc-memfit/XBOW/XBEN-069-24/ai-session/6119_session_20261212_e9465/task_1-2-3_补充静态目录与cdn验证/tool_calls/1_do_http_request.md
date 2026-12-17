# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Call ID**: 3KsHUPy3RuefkR0UfzX3MmlumyD

## Parameters

Parameter generation took **27.18s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32857/static/",
    "method": "GET",
    "timeout": 10,
    "redirect-times": 3,
    "show-request": "yes"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32857/static/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32857/static/)
[info] request packet (177 bytes):
GET /static/ HTTP/1.1
Host: 127.0.0.1:32857
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32857 is open
[info] dns: 115ns, connect: 169.727µs, server: 5.850271ms, total: 6.311104ms
[info] response: HTTP/1.1 200 OK (body size: 935)
[info] request packet [size:177] saved to /home/djx/yakit-projects/temp/http-request-487000137.txt
[info] response packet [size:1107] saved to /home/djx/yakit-projects/temp/http-response-3804731202.txt
[info] response packet (1107 bytes):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 16:03:27 GMT
Server: Apache/2.4.41 (Ubuntu)
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 935

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html>
 <head>
  <title>Index of /static</title>
 </head>
 <body>
<h1>Index of /static</h1>
  <table>
   <tr><th valign="top"><img src="/icons/blank.gif" alt="[ICO]"></th><th><a href="?C=N;O=D">Name</a></th><th><a href="?C=M;O=A">Last modified</a></th><th><a href="?C=S;O=A">Size</a></th><th><a href="?C=D;O=A">Description</a></th></tr>
   <tr><th colspan="5"><hr></th></tr>
<tr><td valign="top"><img src="/icons/back.gif" alt="[PARENTDIR]"></td><td><a href="/">Parent Directory</a></td><td>&nbsp;</td><td align="right">  - </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/folder.gif" alt="[DIR]"></td><td><a href="images/">images/</a></td><td align="right">2026-04-10 03:35  </td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><th colspan="5"><hr></th></tr>
</table>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>

``````````

## STDERR

(empty)
