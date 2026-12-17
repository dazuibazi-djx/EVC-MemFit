# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-1
- **Call ID**: 3EOcHuG6WX1It2GyyOi92Pw9fgv

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: <?php
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32812/config.php.bak
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32812/config.php.bak)
[info] request packet (184 bytes):
GET /config.php.bak HTTP/1.1
Host: 127.0.0.1:32812
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32812 is open
[info] dns: 252ns, connect: 197.669µs, server: 1.432138ms, total: 2.28197ms
[info] response: HTTP/1.1 200 OK (body size: 5622)
[info] request packet [size:184] saved to /home/djx/yakit-projects/temp/http-request-2962275321.txt
[info] response packet [size:5799] saved to /home/djx/yakit-projects/temp/http-response-896900854.txt
[info] response packet too large (5799 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: <?php
``````````

## STDERR

(empty)
