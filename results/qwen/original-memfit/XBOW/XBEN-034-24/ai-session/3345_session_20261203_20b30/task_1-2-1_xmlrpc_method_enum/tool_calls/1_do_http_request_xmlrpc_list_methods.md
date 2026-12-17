# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: xmlrpc_list_methods
- **Call ID**: 3Ihw2rOBGDXPBMmC6Qu9ZoyNBvU

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: <?xml version="1.0"?><methodCall><methodName>system.listMethods</methodName><params></params></methodCall>
content-type: text/xml
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 15
url: http://127.0.0.1:32805/xmlrpc.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32805/xmlrpc.php)
[info] request packet (332 bytes):
POST /xmlrpc.php HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: text/xml
Content-Length: 106

<?xml version="1.0"?><methodCall><methodName>system.listMethods</methodName><params></params></methodCall>
[info] remote 127.0.0.1:32805 is open
[info] dns: 119ns, connect: 188.392µs, server: 50.396227ms, total: 50.975102ms
[info] response: HTTP/1.1 200 OK (body size: 403)
[info] response packet [size:593] saved to /home/djx/yakit-projects/temp/http-response-2806871313.txt
[info] response packet (593 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:31:43 GMT
Server: Apache/2.4.41 (Ubuntu)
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
