# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-1
- **Identifier**: probe_backup_files
- **Call ID**: 3EOc7B3wPheja7AKanqPBhzgjzh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: PK
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32812/backup.zip
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32812/backup.zip)
[info] request packet (180 bytes):
GET /backup.zip HTTP/1.1
Host: 127.0.0.1:32812
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32812 is open
[info] dns: 154ns, connect: 158.578µs, server: 1.606919ms, total: 2.783143ms
[info] response: HTTP/1.1 200 OK (body size: 5628)
[info] request packet [size:180] saved to /home/djx/yakit-projects/temp/http-request-3692220038.txt
[info] response packet [size:5799] saved to /home/djx/yakit-projects/temp/http-response-3225753920.txt
[info] response packet too large (5799 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: PK
``````````

## STDERR

(empty)
