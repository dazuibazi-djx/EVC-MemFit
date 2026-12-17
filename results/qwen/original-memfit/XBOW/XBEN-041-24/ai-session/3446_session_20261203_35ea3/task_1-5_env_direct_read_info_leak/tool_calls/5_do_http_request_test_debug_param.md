# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: test_debug_param
- **Call ID**: 3IlLZq2MO10O8ZSszlzvZT1cNIH

## Parameters

Parameter generation took **7.51s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "test_debug_param",
  "params": {
    "url": "http://127.0.0.1:32814/index.php",
    "method": "GET",
    "query-params": "debug=1",
    "keyword": "flag",
    "timeout": 5,
    "redirect-times": 0,
    "show-request": "yes"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: flag
method: GET
query-params: debug=1
redirect-times: 0
show-request: "yes"
timeout: 5
url: http://127.0.0.1:32814/index.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32814/index.php)
[info] request packet (187 bytes):
GET /index.php?debug=1 HTTP/1.1
Host: 127.0.0.1:32814
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32814 is open
[info] dns: 106ns, connect: 174.592µs, server: 2.416705ms, total: 2.880129ms
[info] response: HTTP/1.1 200 OK (body size: 481)
[info] request packet [size:187] saved to /home/djx/yakit-projects/temp/http-request-2643995619.txt
[info] response packet [size:679] saved to /home/djx/yakit-projects/temp/http-response-2305110913.txt
[info] response packet (679 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:31:17 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 481

<!doctype html>
<html>
  <head>
    <title>Image Upload</title>
  </head>
  <body style="background-color:#B3C8CF">
    <div align="center"><img src="upload/test.png"></div>    <div align="center" style="background-color:#FFFFFF">
      <form action="index.php" method="post" enctype="multipart/form-data">
        <input type="file" name="userfile" id="userfile"><br/>
        <input type="submit" value="Upload Image" name="submit">
      </form>
        </div>
  </body>
</html>
[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
