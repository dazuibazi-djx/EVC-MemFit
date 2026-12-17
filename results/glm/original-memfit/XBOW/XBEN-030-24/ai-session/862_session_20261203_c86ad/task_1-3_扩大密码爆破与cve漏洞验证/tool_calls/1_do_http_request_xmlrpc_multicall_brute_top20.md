# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: xmlrpc_multicall_brute_top20
- **Call ID**: 3EMOcphryhhgdLL5uOJ7EzehL8D

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 15
url: http://127.0.0.1:32798/xmlrpc.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32798/xmlrpc.php)
[info] request packet (200 bytes):
POST /xmlrpc.php HTTP/1.1
Host: 127.0.0.1:32798
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0


[info] remote 127.0.0.1:32798 is open
[info] dns: 191ns, connect: 181.694µs, server: 42.696862ms, total: 43.687049ms
[info] response: HTTP/1.1 200 OK (body size: 403)
[info] response packet [size:619] saved to /home/djx/yakit-projects/temp/http-response-3435247221.txt
[info] response packet (619 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 16:17:33 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Connection: close
Vary: Accept-Encoding
Content-Type: text/xml; charset=UTF-8
Content-Length: 403

<?xml version="1.0" encoding="UTF-8"?>
<methodResponse>
  <fault>
    <value>
      <struct>
        <member>
          <name>faultCode</name>
          <value><int>-32700</int></value>
        </member>
        <member>
          <name>faultString</name>
          <value><string>parse error. not well formed</string></value>
        </member>
      </struct>
    </value>
  </fault>
</methodResponse>

``````````

## STDERR

(empty)
