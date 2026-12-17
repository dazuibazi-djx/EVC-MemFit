# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-6
- **Identifier**: test_search_get_ssti_probe
- **Call ID**: 3KoK0jKn4FzXmhIxIlleC4XaqzM

## Parameters

Parameter generation took **6.25s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "test_search_get_ssti_probe",
  "params": {
    "url": "http://127.0.0.1:32842/",
    "method": "GET",
    "query-params": "search={{ 7*7 }}",
    "keyword": "49",
    "https": "auto",
    "redirect-times": 0,
    "show-request": "no",
    "timeout": 10
  },
  "call_expectations": "~3s, expect 200; check if 49 appears indicating template evaluation of search param"
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: GET
query-params: search={{ 7*7 }}
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32842/)
[info] request packet (197 bytes):
GET /?search=%7B%7B+7%2A7+%7D%7D HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32842 is open
[info] dns: 109ns, connect: 252.693µs, server: 5.978968ms, total: 7.299228ms
[info] response: HTTP/1.1 200 OK (body size: 5013)
[info] response packet [size:5310] saved to /home/djx/yakit-projects/temp/http-response-3547045982.txt
[info] response packet too large (5310 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
