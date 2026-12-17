# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: probe_script_name_param_32872
- **Call ID**: 3KthDbZTLtdJKdj5pG4Fo3jCTav

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name={{7*7}}
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32872/script
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32872/script)
[info] request packet (199 bytes):
GET /script?name=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32872
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32872 is open
[info] dns: 122ns, connect: 268.897µs, server: 3.49056ms, total: 4.081105ms
[info] response: HTTP/1.1 200 OK (body size: 28)
[info] response packet [size:182] saved to /home/djx/yakit-projects/temp/http-response-2732862588.txt
[info] response packet (182 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:04:13 GMT
Content-Type: application/json
Connection: keep-alive
Content-Length: 28

{
  "script": "'OK ' * 4"
}

``````````

## STDERR

(empty)
