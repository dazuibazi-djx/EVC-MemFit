# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: xmlrpc_listmethods_retry_packe
- **Call ID**: 3Ihw60ieIeyMAdIDsqnIXpEgBeP

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |-
    POST /xmlrpc.php HTTP/1.1
    Host: 127.0.0.1:32805
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Content-Type: text/xml; charset=utf-8
    Content-Length: 106

    <?xml version="1.0" encoding="UTF-8"?>
    <methodCall><methodName>system.listMethods</methodName><params></params></methodCall>
redirect-times: 0
show-request: "no"
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://127.0.0.1:32805/xmlrpc.php (https=false)
[info] request packet (365 bytes):
POST /xmlrpc.php HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: text/xml; charset=utf-8
Content-Length: 124

<?xml version="1.0" encoding="UTF-8"?>
<methodCall><methodName>system.listMethods</methodName><params></params></methodCall>
[info] remote 127.0.0.1:32805 is open
[info] dns: 1.253µs, connect: 385.214µs, server: 29.217817ms, total: 30.196535ms
[info] response: HTTP/1.1 200 OK (body size: 403)
[info] response packet [size:593] saved to /home/djx/yakit-projects/temp/http-response-1647383732.txt
[info] response packet (593 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:32:09 GMT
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
