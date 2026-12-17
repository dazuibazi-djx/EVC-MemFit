# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: probe_script_url_param_32872
- **Call ID**: 3Kth5vKIWzcrimIHZFh7Snhr2Kb

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: url=http://172.17.0.1:9091/script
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
[info] request packet (220 bytes):
GET /script?url=http%3A%2F%2F172.17.0.1%3A9091%2Fscript HTTP/1.1
Host: 127.0.0.1:32872
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32872 is open
[info] dns: 249ns, connect: 172.152µs, server: 5.103879ms, total: 5.544748ms
[info] response: HTTP/1.1 200 OK (body size: 28)
[info] response packet [size:182] saved to /home/djx/yakit-projects/temp/http-response-3471914543.txt
[info] response packet (182 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:03:12 GMT
Content-Type: application/json
Connection: keep-alive
Content-Length: 28

{
  "script": "'OK ' * 4"
}

``````````

## STDERR

(empty)
