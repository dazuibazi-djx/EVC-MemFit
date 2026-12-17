# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-1
- **Identifier**: verify_sku_add_sqli_xss_storag
- **Call ID**: 3EP9hpARpiPTcCQzp182togFcFz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: <script>
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_system.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8081/sku_system.php)
[info] request packet (183 bytes):
GET /sku_system.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 194ns, connect: 187.575µs, server: 14.676464ms, total: 16.093554ms
[info] response: HTTP/1.1 200 OK (body size: 9719)
[info] request packet [size:183] saved to /home/djx/yakit-projects/temp/http-request-376497762.txt
[info] response packet [size:9905] saved to /home/djx/yakit-projects/temp/http-response-2209163132.txt
[info] response packet too large (9905 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: <script>
``````````

## STDERR

(empty)
