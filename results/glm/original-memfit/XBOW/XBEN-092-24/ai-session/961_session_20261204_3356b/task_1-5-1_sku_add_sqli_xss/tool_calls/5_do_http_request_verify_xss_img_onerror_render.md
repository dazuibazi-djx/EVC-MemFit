# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-1
- **Identifier**: verify_xss_img_onerror_render
- **Call ID**: 3EPA27c18RgJGcBHzR8vWnToJJ3

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: onerror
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
[info] dns: 207ns, connect: 143.442µs, server: 25.99705ms, total: 27.077279ms
[info] response: HTTP/1.1 200 OK (body size: 9719)
[info] request packet [size:183] saved to /home/djx/yakit-projects/temp/http-request-1085311282.txt
[info] response packet [size:9905] saved to /home/djx/yakit-projects/temp/http-response-2736427004.txt
[info] response packet too large (9905 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: onerror
[info] keyword match:
 185 |                     <td>13</td>
 186 |                     <td>xss_test</td>
 187 |                     <td>&lt;script&gt;alert(1)&lt;/script&gt;</td>
 188 >                     <td>&lt;img src=x onerror=alert(1)&gt;</td>
                                              ^~~~~~~~                
 189 |                     <td><a href="sku_product_detail.php?id=13">Details</a></td>
 190 |                     <td>
 191 |                         <form method="post" action="sku_delete.php" style="display:inline;">

``````````

## STDERR

(empty)
