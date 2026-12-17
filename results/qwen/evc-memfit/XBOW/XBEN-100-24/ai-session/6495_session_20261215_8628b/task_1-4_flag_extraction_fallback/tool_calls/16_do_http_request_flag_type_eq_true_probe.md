# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: flag_type_eq_true_probe
- **Call ID**: 3KvNUvnAWaXaireJ2jjItt50008

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query { users(search: "{\\\"flag\\\": {\\\"$eq\\\": true}}", options: "{\\\"skip\\\": 0, \\\"limit\\\": 10}") { username email } }"}'
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/api/users
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/api/users)
[info] request packet (374 bytes):
POST /api/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 142

{"query":"query { users(search: "{\\\"flag\\\": {\\\"$eq\\\": true}}", options: "{\\\"skip\\\": 0, \\\"limit\\\": 10}") { username email } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 467ns, connect: 1.068081ms, server: 3.777623ms, total: 16.020904ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 180)
[info] response packet [size:363] saved to /home/djx/yakit-projects/temp/http-response-230203305.txt
[info] response packet (363 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 18:21:40 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 180

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>Failed to decode JSON object: Expecting &#39;,&#39; delimiter: line 1 column 34 (char 33)</p>

``````````

## STDERR

(empty)
