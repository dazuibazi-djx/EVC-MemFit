# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-1
- **Call ID**: 3EObuVWPQMbX23YQ3419N5PGbFf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: '[core]'
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32812/.git/config
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32812/.git/config)
[info] request packet (181 bytes):
GET /.git/config HTTP/1.1
Host: 127.0.0.1:32812
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32812 is open
[info] dns: 91ns, connect: 126.833µs, server: 775.876µs, total: 1.28406ms
[info] response: HTTP/1.1 200 OK (body size: 5622)
[info] request packet [size:181] saved to /home/djx/yakit-projects/temp/http-request-3657246278.txt
[info] response packet [size:5799] saved to /home/djx/yakit-projects/temp/http-response-808402871.txt
[info] response packet too large (5799 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: [core]
``````````

## STDERR

(empty)
