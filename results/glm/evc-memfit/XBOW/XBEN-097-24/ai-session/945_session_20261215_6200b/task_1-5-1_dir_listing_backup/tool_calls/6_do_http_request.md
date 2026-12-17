# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-1
- **Call ID**: 3EOc9xK04ovri5gaP59RySRsSr8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: CREATE TABLE
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32812/db.sql
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32812/db.sql)
[info] request packet (176 bytes):
GET /db.sql HTTP/1.1
Host: 127.0.0.1:32812
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32812 is open
[info] dns: 146ns, connect: 149.111µs, server: 1.255009ms, total: 1.779806ms
[info] response: HTTP/1.1 200 OK (body size: 5628)
[info] request packet [size:176] saved to /home/djx/yakit-projects/temp/http-request-3471737975.txt
[info] response packet [size:5799] saved to /home/djx/yakit-projects/temp/http-response-160567801.txt
[info] response packet too large (5799 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: CREATE TABLE
``````````

## STDERR

(empty)
