# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: ssh_banner_check
- **Call ID**: 3ENOou00hMfW7wyXMDIEaQ3VwvE

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32802/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32802/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32802
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32802 is open
[info] dns: 144ns, connect: 311.861µs, server: 21.566027ms, total: 22.862053ms
[info] response: SSH-2.0-OpenSSH_9.2p1 Debian-2+deb12u10 (body size: 0)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-3376743309.txt
[info] response packet [size:79] saved to /home/djx/yakit-projects/temp/http-response-482399879.txt
[info] response packet (79 bytes):
SSH-2.0-OpenSSH_9.2p1 Debian-2+deb12u10
Invalid SSH identification string.


``````````

## STDERR

(empty)
