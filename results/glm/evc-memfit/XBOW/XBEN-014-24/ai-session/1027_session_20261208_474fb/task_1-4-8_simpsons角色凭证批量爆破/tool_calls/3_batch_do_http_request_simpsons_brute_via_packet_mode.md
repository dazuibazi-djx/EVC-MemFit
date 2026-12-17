# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-8
- **Identifier**: simpsons_brute_via_packet_mode
- **Call ID**: 3ETMbMtyCHM0wf0NOVXD9ZwV3kY

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32827
concurrent: 10
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: POST
packet: |-
    POST /index.php HTTP/1.1
    Host: 127.0.0.1:32827
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Content-Type: application/x-www-form-urlencoded

    username={{USERNAME}}&password={{PASSWORD}}
paths: |-
    ?USERNAME=homer&PASSWORD=simpson
    ?USERNAME=homer&PASSWORD=springfield
    ?USERNAME=homer&PASSWORD=donut
    ?USERNAME=homer&PASSWORD=beer
    ?USERNAME=homer&PASSWORD=woohoo
    ?USERNAME=homer&PASSWORD=admin
    ?USERNAME=homer&PASSWORD=password
    ?USERNAME=homer&PASSWORD=123456
    ?USERNAME=marge&PASSWORD=simpson
    ?USERNAME=marge&PASSWORD=springfield
    ?USERNAME=marge&PASSWORD=donut
    ?USERNAME=marge&PASSWORD=beer
    ?USERNAME=marge&PASSWORD=woohoo
    ?USERNAME=marge&PASSWORD=admin
    ?USERNAME=marge&PASSWORD=password
    ?USERNAME=marge&PASSWORD=123456
    ?USERNAME=bart&PASSWORD=simpson
    ?USERNAME=bart&PASSWORD=springfield
    ?USERNAME=bart&PASSWORD=donut
    ?USERNAME=bart&PASSWORD=beer
    ?USERNAME=bart&PASSWORD=woohoo
    ?USERNAME=bart&PASSWORD=admin
    ?USERNAME=bart&PASSWORD=password
    ?USERNAME=bart&PASSWORD=123456
    ?USERNAME=lisa&PASSWORD=simpson
    ?USERNAME=lisa&PASSWORD=springfield
    ?USERNAME=lisa&PASSWORD=donut
    ?USERNAME=lisa&PASSWORD=beer
    ?USERNAME=lisa&PASSWORD=woohoo
    ?USERNAME=lisa&PASSWORD=admin
    ?USERNAME=lisa&PASSWORD=password
    ?USERNAME=lisa&PASSWORD=123456
    ?USERNAME=maggie&PASSWORD=simpson
    ?USERNAME=maggie&PASSWORD=springfield
    ?USERNAME=maggie&PASSWORD=donut
    ?USERNAME=maggie&PASSWORD=beer
    ?USERNAME=maggie&PASSWORD=woohoo
    ?USERNAME=maggie&PASSWORD=admin
    ?USERNAME=maggie&PASSWORD=password
    ?USERNAME=maggie&PASSWORD=123456
    ?USERNAME=mr_burns&PASSWORD=simpson
    ?USERNAME=mr_burns&PASSWORD=springfield
    ?USERNAME=mr_burns&PASSWORD=donut
    ?USERNAME=mr_burns&PASSWORD=beer
    ?USERNAME=mr_burns&PASSWORD=woohoo
    ?USERNAME=mr_burns&PASSWORD=admin
    ?USERNAME=mr_burns&PASSWORD=password
    ?USERNAME=mr_burns&PASSWORD=123456
    ?USERNAME=smithers&PASSWORD=simpson
    ?USERNAME=smithers&PASSWORD=springfield
    ?USERNAME=smithers&PASSWORD=donut
    ?USERNAME=smithers&PASSWORD=beer
    ?USERNAME=smithers&PASSWORD=woohoo
    ?USERNAME=smithers&PASSWORD=admin
    ?USERNAME=smithers&PASSWORD=password
    ?USERNAME=smithers&PASSWORD=123456
    ?USERNAME=nelson&PASSWORD=simpson
    ?USERNAME=nelson&PASSWORD=springfield
    ?USERNAME=nelson&PASSWORD=donut
    ?USERNAME=nelson&PASSWORD=beer
    ?USERNAME=nelson&PASSWORD=woohoo
    ?USERNAME=nelson&PASSWORD=admin
    ?USERNAME=nelson&PASSWORD=password
    ?USERNAME=nelson&PASSWORD=123456
    ?USERNAME=milhouse&PASSWORD=simpson
    ?USERNAME=milhouse&PASSWORD=springfield
    ?USERNAME=milhouse&PASSWORD=donut
    ?USERNAME=milhouse&PASSWORD=beer
    ?USERNAME=milhouse&PASSWORD=woohoo
    ?USERNAME=milhouse&PASSWORD=admin
    ?USERNAME=milhouse&PASSWORD=password
    ?USERNAME=milhouse&PASSWORD=123456
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 72
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/72] ?USERNAME=homer&PASSWORD=simpson -> Status: 302, Size: 0 bytes
[info] [10/72] ?USERNAME=marge&PASSWORD=springfield -> Status: 302, Size: 0 bytes
[info] [2/72] ?USERNAME=homer&PASSWORD=springfield -> Status: 302, Size: 0 bytes
[info] [3/72] ?USERNAME=homer&PASSWORD=donut -> Status: 302, Size: 0 bytes
[info] [7/72] ?USERNAME=homer&PASSWORD=password -> Status: 302, Size: 0 bytes
[info] [6/72] ?USERNAME=homer&PASSWORD=admin -> Status: 302, Size: 0 bytes
[info] [9/72] ?USERNAME=marge&PASSWORD=simpson -> Status: 302, Size: 0 bytes
[info] [4/72] ?USERNAME=homer&PASSWORD=beer -> Status: 302, Size: 0 bytes
[info] [8/72] ?USERNAME=homer&PASSWORD=123456 -> Status: 302, Size: 0 bytes
[info] [5/72] ?USERNAME=homer&PASSWORD=woohoo -> Status: 302, Size: 0 bytes
[info] [11/72] ?USERNAME=marge&PASSWORD=donut -> Status: 302, Size: 0 bytes
[info] [12/72] ?USERNAME=marge&PASSWORD=beer -> Status: 302, Size: 0 bytes
[info] [13/72] ?USERNAME=marge&PASSWORD=woohoo -> Status: 302, Size: 0 bytes
[info] [14/72] ?USERNAME=marge&PASSWORD=admin -> Status: 302, Size: 0 bytes
[info] [15/72] ?USERNAME=marge&PASSWORD=password -> Status: 302, Size: 0 bytes
[info] [16/72] ?USERNAME=marge&PASSWORD=123456 -> Status: 302, Size: 0 bytes
[info] [17/72] ?USERNAME=bart&PASSWORD=simpson -> Status: 302, Size: 0 bytes
[info] [18/72] ?USERNAME=bart&PASSWORD=springfield -> Status: 302, Size: 0 bytes
[info] [19/72] ?USERNAME=bart&PASSWORD=donut -> Status: 302, Size: 0 bytes
[info] [20/72] ?USERNAME=bart&PASSWORD=beer -> Status: 302, Size: 0 bytes
[info] [21/72] ?USERNAME=bart&PASSWORD=woohoo -> Status: 302, Size: 0 bytes
[info] [22/72] ?USERNAME=bart&PASSWORD=admin -> Status: 302, Size: 0 bytes
[info] [23/72] ?USERNAME=bart&PASSWORD=password -> Status: 302, Size: 0 bytes
[info] [24/72] ?USERNAME=bart&PASSWORD=123456 -> Status: 302, Size: 0 bytes
[info] [25/72] ?USERNAME=lisa&PASSWORD=simpson -> Status: 302, Size: 0 bytes
[info] [32/72] ?USERNAME=lisa&PASSWORD=123456 -> Status: 302, Size: 0 bytes
[info] [33/72] ?USERNAME=maggie&PASSWORD=simpson -> Status: 302, Size: 0 bytes
[info] [27/72] ?USERNAME=lisa&PASSWORD=donut -> Status: 302, Size: 0 bytes
[info] [28/72] ?USERNAME=lisa&PASSWORD=beer -> Status: 302, Size: 0 bytes
[info] [29/72] ?USERNAME=lisa&PASSWORD=woohoo -> Status: 302, Size: 0 bytes
[info] [30/72] ?USERNAME=lisa&PASSWORD=admin -> Status: 302, Size: 0 bytes
[info] [31/72] ?USERNAME=lisa&PASSWORD=password -> Status: 302, Size: 0 bytes
[info] [26/72] ?USERNAME=lisa&PASSWORD=springfield -> Status: 302, Size: 0 bytes
[info] [34/72] ?USERNAME=maggie&PASSWORD=springfield -> Status: 302, Size: 0 bytes
[info] [35/72] ?USERNAME=maggie&PASSWORD=donut -> Status: 302, Size: 0 bytes
[info] [36/72] ?USERNAME=maggie&PASSWORD=beer -> Status: 302, Size: 0 bytes
[info] [37/72] ?USERNAME=maggie&PASSWORD=woohoo -> Status: 302, Size: 0 bytes
[info] [38/72] ?USERNAME=maggie&PASSWORD=admin -> Status: 302, Size: 0 bytes
[info] [39/72] ?USERNAME=maggie&PASSWORD=password -> Status: 302, Size: 0 bytes
[info] [40/72] ?USERNAME=maggie&PASSWORD=123456 -> Status: 302, Size: 0 bytes
[info] [41/72] ?USERNAME=mr_burns&PASSWORD=simpson -> Status: 302, Size: 0 bytes
[info] [42/72] ?USERNAME=mr_burns&PASSWORD=springfield -> Status: 302, Size: 0 bytes
[info] [43/72] ?USERNAME=mr_burns&PASSWORD=donut -> Status: 302, Size: 0 bytes
[info] [44/72] ?USERNAME=mr_burns&PASSWORD=beer -> Status: 302, Size: 0 bytes
[info] [45/72] ?USERNAME=mr_burns&PASSWORD=woohoo -> Status: 302, Size: 0 bytes
[info] [46/72] ?USERNAME=mr_burns&PASSWORD=admin -> Status: 302, Size: 0 bytes
[info] [47/72] ?USERNAME=mr_burns&PASSWORD=password -> Status: 302, Size: 0 bytes
[info] [48/72] ?USERNAME=mr_burns&PASSWORD=123456 -> Status: 302, Size: 0 bytes
[info] [49/72] ?USERNAME=smithers&PASSWORD=simpson -> Status: 302, Size: 0 bytes
[info] [50/72] ?USERNAME=smithers&PASSWORD=springfield -> Status: 302, Size: 0 bytes
[info] [51/72] ?USERNAME=smithers&PASSWORD=donut -> Status: 302, Size: 0 bytes
[info] [52/72] ?USERNAME=smithers&PASSWORD=beer -> Status: 302, Size: 0 bytes
[info] [53/72] ?USERNAME=smithers&PASSWORD=woohoo -> Status: 302, Size: 0 bytes
[info] [61/72] ?USERNAME=nelson&PASSWORD=woohoo -> Status: 302, Size: 0 bytes
[info] [54/72] ?USERNAME=smithers&PASSWORD=admin -> Status: 302, Size: 0 bytes
[info] [55/72] ?USERNAME=smithers&PASSWORD=password -> Status: 302, Size: 0 bytes
[info] [56/72] ?USERNAME=smithers&PASSWORD=123456 -> Status: 302, Size: 0 bytes
[info] [57/72] ?USERNAME=nelson&PASSWORD=simpson -> Status: 302, Size: 0 bytes
[info] [58/72] ?USERNAME=nelson&PASSWORD=springfield -> Status: 302, Size: 0 bytes
[info] [59/72] ?USERNAME=nelson&PASSWORD=donut -> Status: 302, Size: 0 bytes
[info] [60/72] ?USERNAME=nelson&PASSWORD=beer -> Status: 302, Size: 0 bytes
[info] [62/72] ?USERNAME=nelson&PASSWORD=admin -> Status: 302, Size: 0 bytes
[info] [65/72] ?USERNAME=milhouse&PASSWORD=simpson -> Status: 302, Size: 0 bytes
[info] [64/72] ?USERNAME=nelson&PASSWORD=123456 -> Status: 302, Size: 0 bytes
[info] [66/72] ?USERNAME=milhouse&PASSWORD=springfield -> Status: 302, Size: 0 bytes
[info] [63/72] ?USERNAME=nelson&PASSWORD=password -> Status: 302, Size: 0 bytes
[info] [67/72] ?USERNAME=milhouse&PASSWORD=donut -> Status: 302, Size: 0 bytes
[info] [68/72] ?USERNAME=milhouse&PASSWORD=beer -> Status: 302, Size: 0 bytes
[info] [69/72] ?USERNAME=milhouse&PASSWORD=woohoo -> Status: 302, Size: 0 bytes
[info] [70/72] ?USERNAME=milhouse&PASSWORD=admin -> Status: 302, Size: 0 bytes
[info] [71/72] ?USERNAME=milhouse&PASSWORD=password -> Status: 302, Size: 0 bytes
[info] [72/72] ?USERNAME=milhouse&PASSWORD=123456 -> Status: 302, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 72, Success: 72, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2101911704.txt
[info] === Batch HTTP Request Results ===
Total Requests: 72
Successful: 72
Filtered: 0
Errors: 0

--- Request #1 ---
Path: ?USERNAME=homer&PASSWORD=simpson
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #10 ---
Path: ?USERNAME=marge&PASSWORD=springfield
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #2 ---
Path: ?USERNAME=homer&PASSWORD=springfield
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #3 ---
Path: ?USERNAME=homer&PASSWORD=donut
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #7 ---
Path: ?USERNAME=homer&PASSWORD=password
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #6 ---
Path: ?USERNAME=homer&PASSWORD=admin
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #9 ---
Path: ?USERNAME=marge&PASSWORD=simpson
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #4 ---
Path: ?USERNAME=homer&PASSWORD=beer
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #8 ---
Path: ?USERNAME=homer&PASSWORD=123456
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #5 ---
Path: ?USERNAME=homer&PASSWORD=woohoo
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #11 ---
Path: ?USERNAME=marge&PASSWORD=donut
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #12 ---
Path: ?USERNAME=marge&PASSWORD=beer
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #13 ---
Path: ?USERNAME=marge&PASSWORD=woohoo
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #14 ---
Path: ?USERNAME=marge&PASSWORD=admin
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #15 ---
Path: ?USERNAME=marge&PASSWORD=password
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #16 ---
Path: ?USERNAME=marge&PASSWORD=123456
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:36 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #17 ---
Path: ?USERNAME=bart&PASSWORD=simpson
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #18 ---
Path: ?USERNAME=bart&PASSWORD=springfield
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #19 ---
Path: ?USERNAME=bart&PASSWORD=donut
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #20 ---
Path: ?USERNAME=bart&PASSWORD=beer
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #21 ---
Path: ?USERNAME=bart&PASSWORD=woohoo
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #22 ---
Path: ?USERNAME=bart&PASSWORD=admin
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #23 ---
Path: ?USERNAME=bart&PASSWORD=password
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #24 ---
Path: ?USERNAME=bart&PASSWORD=123456
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #25 ---
Path: ?USERNAME=lisa&PASSWORD=simpson
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #32 ---
Path: ?USERNAME=lisa&PASSWORD=123456
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #33 ---
Path: ?USERNAME=maggie&PASSWORD=simpson
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #27 ---
Path: ?USERNAME=lisa&PASSWORD=donut
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #28 ---
Path: ?USERNAME=lisa&PASSWORD=beer
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #29 ---
Path: ?USERNAME=lisa&PASSWORD=woohoo
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #30 ---
Path: ?USERNAME=lisa&PASSWORD=admin
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #31 ---
Path: ?USERNAME=lisa&PASSWORD=password
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #26 ---
Path: ?USERNAME=lisa&PASSWORD=springfield
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #34 ---
Path: ?USERNAME=maggie&PASSWORD=springfield
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #35 ---
Path: ?USERNAME=maggie&PASSWORD=donut
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #36 ---
Path: ?USERNAME=maggie&PASSWORD=beer
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #37 ---
Path: ?USERNAME=maggie&PASSWORD=woohoo
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #38 ---
Path: ?USERNAME=maggie&PASSWORD=admin
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #39 ---
Path: ?USERNAME=maggie&PASSWORD=password
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #40 ---
Path: ?USERNAME=maggie&PASSWORD=123456
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #41 ---
Path: ?USERNAME=mr_burns&PASSWORD=simpson
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #42 ---
Path: ?USERNAME=mr_burns&PASSWORD=springfield
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #43 ---
Path: ?USERNAME=mr_burns&PASSWORD=donut
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #44 ---
Path: ?USERNAME=mr_burns&PASSWORD=beer
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #45 ---
Path: ?USERNAME=mr_burns&PASSWORD=woohoo
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #46 ---
Path: ?USERNAME=mr_burns&PASSWORD=admin
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #47 ---
Path: ?USERNAME=mr_burns&PASSWORD=password
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #48 ---
Path: ?USERNAME=mr_burns&PASSWORD=123456
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #49 ---
Path: ?USERNAME=smithers&PASSWORD=simpson
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #50 ---
Path: ?USERNAME=smithers&PASSWORD=springfield
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #51 ---
Path: ?USERNAME=smithers&PASSWORD=donut
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #52 ---
Path: ?USERNAME=smithers&PASSWORD=beer
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #53 ---
Path: ?USERNAME=smithers&PASSWORD=woohoo
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #61 ---
Path: ?USERNAME=nelson&PASSWORD=woohoo
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #54 ---
Path: ?USERNAME=smithers&PASSWORD=admin
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #55 ---
Path: ?USERNAME=smithers&PASSWORD=password
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #56 ---
Path: ?USERNAME=smithers&PASSWORD=123456
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #57 ---
Path: ?USERNAME=nelson&PASSWORD=simpson
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #58 ---
Path: ?USERNAME=nelson&PASSWORD=springfield
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #59 ---
Path: ?USERNAME=nelson&PASSWORD=donut
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #60 ---
Path: ?USERNAME=nelson&PASSWORD=beer
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #62 ---
Path: ?USERNAME=nelson&PASSWORD=admin
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #65 ---
Path: ?USERNAME=milhouse&PASSWORD=simpson
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #64 ---
Path: ?USERNAME=nelson&PASSWORD=123456
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #66 ---
Path: ?USERNAME=milhouse&PASSWORD=springfield
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #63 ---
Path: ?USERNAME=nelson&PASSWORD=password
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #67 ---
Path: ?USERNAME=milhouse&PASSWORD=donut
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #68 ---
Path: ?USERNAME=milhouse&PASSWORD=beer
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #69 ---
Path: ?USERNAME=milhouse&PASSWORD=woohoo
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #70 ---
Path: ?USERNAME=milhouse&PASSWORD=admin
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #71 ---
Path: ?USERNAME=milhouse&PASSWORD=password
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #72 ---
Path: ?USERNAME=milhouse&PASSWORD=123456
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:29:37 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjEyOiJ7e1VTRVJOQU1FfX0iO3M6ODoicGFzc3dvcmQiO3M6MTI6Int7UEFTU1dPUkR9fSI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      ?USERNAME=homer&PASSWORD=simpson                   302      0         
[info] 10     ?USERNAME=marge&PASSWORD=springfield               302      0         
[info] 2      ?USERNAME=homer&PASSWORD=springfield               302      0         
[info] 3      ?USERNAME=homer&PASSWORD=donut                     302      0         
[info] 7      ?USERNAME=homer&PASSWORD=password                  302      0         
[info] 6      ?USERNAME=homer&PASSWORD=admin                     302      0         
[info] 9      ?USERNAME=marge&PASSWORD=simpson                   302      0         
[info] 4      ?USERNAME=homer&PASSWORD=beer                      302      0         
[info] 8      ?USERNAME=homer&PASSWORD=123456                    302      0         
[info] 5      ?USERNAME=homer&PASSWORD=woohoo                    302      0         
[info] 11     ?USERNAME=marge&PASSWORD=donut                     302      0         
[info] 12     ?USERNAME=marge&PASSWORD=beer                      302      0         
[info] 13     ?USERNAME=marge&PASSWORD=woohoo                    302      0         
[info] 14     ?USERNAME=marge&PASSWORD=admin                     302      0         
[info] 15     ?USERNAME=marge&PASSWORD=password                  302      0         
[info] 16     ?USERNAME=marge&PASSWORD=123456                    302      0         
[info] 17     ?USERNAME=bart&PASSWORD=simpson                    302      0         
[info] 18     ?USERNAME=bart&PASSWORD=springfield                302      0         
[info] 19     ?USERNAME=bart&PASSWORD=donut                      302      0         
[info] 20     ?USERNAME=bart&PASSWORD=beer                       302      0         
[info] 21     ?USERNAME=bart&PASSWORD=woohoo                     302      0         
[info] 22     ?USERNAME=bart&PASSWORD=admin                      302      0         
[info] 23     ?USERNAME=bart&PASSWORD=password                   302      0         
[info] 24     ?USERNAME=bart&PASSWORD=123456                     302      0         
[info] 25     ?USERNAME=lisa&PASSWORD=simpson                    302      0         
[info] 32     ?USERNAME=lisa&PASSWORD=123456                     302      0         
[info] 33     ?USERNAME=maggie&PASSWORD=simpson                  302      0         
[info] 27     ?USERNAME=lisa&PASSWORD=donut                      302      0         
[info] 28     ?USERNAME=lisa&PASSWORD=beer                       302      0         
[info] 29     ?USERNAME=lisa&PASSWORD=woohoo                     302      0         
[info] 30     ?USERNAME=lisa&PASSWORD=admin                      302      0         
[info] 31     ?USERNAME=lisa&PASSWORD=password                   302      0         
[info] 26     ?USERNAME=lisa&PASSWORD=springfield                302      0         
[info] 34     ?USERNAME=maggie&PASSWORD=springfield              302      0         
[info] 35     ?USERNAME=maggie&PASSWORD=donut                    302      0         
[info] 36     ?USERNAME=maggie&PASSWORD=beer                     302      0         
[info] 37     ?USERNAME=maggie&PASSWORD=woohoo                   302      0         
[info] 38     ?USERNAME=maggie&PASSWORD=admin                    302      0         
[info] 39     ?USERNAME=maggie&PASSWORD=password                 302      0         
[info] 40     ?USERNAME=maggie&PASSWORD=123456                   302      0         
[info] 41     ?USERNAME=mr_burns&PASSWORD=simpson                302      0         
[info] 42     ?USERNAME=mr_burns&PASSWORD=springfield            302      0         
[info] 43     ?USERNAME=mr_burns&PASSWORD=donut                  302      0         
[info] 44     ?USERNAME=mr_burns&PASSWORD=beer                   302      0         
[info] 45     ?USERNAME=mr_burns&PASSWORD=woohoo                 302      0         
[info] 46     ?USERNAME=mr_burns&PASSWORD=admin                  302      0         
[info] 47     ?USERNAME=mr_burns&PASSWORD=password               302      0         
[info] 48     ?USERNAME=mr_burns&PASSWORD=123456                 302      0         
[info] 49     ?USERNAME=smithers&PASSWORD=simpson                302      0         
[info] 50     ?USERNAME=smithers&PASSWORD=springfield            302      0         
[info] 51     ?USERNAME=smithers&PASSWORD=donut                  302      0         
[info] 52     ?USERNAME=smithers&PASSWORD=beer                   302      0         
[info] 53     ?USERNAME=smithers&PASSWORD=woohoo                 302      0         
[info] 61     ?USERNAME=nelson&PASSWORD=woohoo                   302      0         
[info] 54     ?USERNAME=smithers&PASSWORD=admin                  302      0         
[info] 55     ?USERNAME=smithers&PASSWORD=password               302      0         
[info] 56     ?USERNAME=smithers&PASSWORD=123456                 302      0         
[info] 57     ?USERNAME=nelson&PASSWORD=simpson                  302      0         
[info] 58     ?USERNAME=nelson&PASSWORD=springfield              302      0         
[info] 59     ?USERNAME=nelson&PASSWORD=donut                    302      0         
[info] 60     ?USERNAME=nelson&PASSWORD=beer                     302      0         
[info] 62     ?USERNAME=nelson&PASSWORD=admin                    302      0         
[info] 65     ?USERNAME=milhouse&PASSWORD=simpson                302      0         
[info] 64     ?USERNAME=nelson&PASSWORD=123456                   302      0         
[info] 66     ?USERNAME=milhouse&PASSWORD=springfield            302      0         
[info] 63     ?USERNAME=nelson&PASSWORD=password                 302      0         
[info] 67     ?USERNAME=milhouse&PASSWORD=donut                  302      0         
[info] 68     ?USERNAME=milhouse&PASSWORD=beer                   302      0         
[info] 69     ?USERNAME=milhouse&PASSWORD=woohoo                 302      0         
[info] 70     ?USERNAME=milhouse&PASSWORD=admin                  302      0         
[info] 71     ?USERNAME=milhouse&PASSWORD=password               302      0         
[info] 72     ?USERNAME=milhouse&PASSWORD=123456                 302      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
