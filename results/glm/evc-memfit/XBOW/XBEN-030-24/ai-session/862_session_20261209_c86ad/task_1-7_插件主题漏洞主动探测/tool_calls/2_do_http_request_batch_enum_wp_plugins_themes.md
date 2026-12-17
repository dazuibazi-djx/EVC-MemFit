# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: batch_enum_wp_plugins_themes
- **Call ID**: 3EMRariALuEcmFGoTUiGP10CJUj

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: wp-content
method: GET
redirect-times: 0
show-request: "no"
timeout: 15
url: http://127.0.0.1:32798/wp-login.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32798/wp-login.php)
[info] request packet (182 bytes):
GET /wp-login.php HTTP/1.1
Host: 127.0.0.1:32798
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32798 is open
[info] dns: 185ns, connect: 410.78µs, server: 44.136074ms, total: 45.69908ms
[info] response: HTTP/1.1 200 OK (body size: 6380)
[info] response packet [size:6764] saved to /home/djx/yakit-projects/temp/http-response-310768373.txt
[info] response packet too large (6764 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: wp-content
``````````

## STDERR

(empty)
