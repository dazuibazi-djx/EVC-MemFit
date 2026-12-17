# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-4
- **Identifier**: home_auth_check_49
- **Call ID**: 3KoIaB9JeS97l2hf31gEKDELq2M

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=u0c04gtb0m5fu6835k100ncxal2x6p2d; csrftoken=pVMGYK3GMWQ1MmncAoapFtWY24Hko3qM'
https: auto
keyword: "49"
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32842/)
[info] request packet (266 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=u0c04gtb0m5fu6835k100ncxal2x6p2d; csrftoken=pVMGYK3GMWQ1MmncAoapFtWY24Hko3qM


[info] remote 127.0.0.1:32842 is open
[info] dns: 137ns, connect: 176.543µs, server: 16.123573ms, total: 17.282346ms
[info] response: HTTP/1.1 200 OK (body size: 5486)
[info] request packet [size:266] saved to /home/djx/yakit-projects/temp/http-request-3241744558.txt
[info] response packet [size:5783] saved to /home/djx/yakit-projects/temp/http-response-88187584.txt
[info] response packet too large (5783 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
