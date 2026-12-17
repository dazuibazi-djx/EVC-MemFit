# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Call ID**: 3ENY6ptwa0LDcGZnRcUa1RVCdEB

## Parameters

Parameter generation took **3.55s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:8080/",
    "method": "GET",
    "timeout": 10,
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
url: http://127.0.0.1:8080/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8080/)
[info] request packet (169 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8080 is open
[info] dns: 439ns, connect: 138.837µs, server: 5.719536ms, total: 6.110216ms
[info] response: HTTP/1.1 200 OK (body size: 324)
[info] request packet [size:169] saved to /home/djx/yakit-projects/temp/http-request-3954755040.txt
[info] response packet [size:522] saved to /home/djx/yakit-projects/temp/http-response-105520216.txt
[info] response packet (522 bytes):
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 02:05:27 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 324

<!DOCTYPE html>
<html>
<head>
    <title>Submit a username</title>
</head>
<body>
    <h3>Check article availability. Type the name or model. </h3>
    <form action="" method="POST">        
        <input type="text" id="name" name="name" required>
        <button type="submit">Submit</button>
    </form>

</body>
</html>
``````````

## STDERR

(empty)
