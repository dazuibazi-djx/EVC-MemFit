# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-12
- **Identifier**: auth_home_check_template_trace
- **Call ID**: 3IxJyTEn8h2NzoyPsRn0z6Qyw69

## Parameters

Parameter generation took **5.83s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32831/",
    "headers": "Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy; csrftoken=KlpcKGw7MVDOsYgpuoBP4oqg0Z4sksdz",
    "method": "GET",
    "regexp-match": "49|\\{\\{|hello|Hello|premium|Premium",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "no"
  },
  "identifier": "auth_home_check_template_traces",
  "call_expectations": "~2s, success when regexp finds any template evaluation traces (49 from math, {{ literal, or premium-specific greetings); if no match then root page has no dynamic rendering of user data"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy; csrftoken=KlpcKGw7MVDOsYgpuoBP4oqg0Z4sksdz'
https: auto
method: GET
redirect-times: 0
regexp-match: 49|\{\{|hello|Hello|premium|Premium
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32831/)
[info] request packet (266 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy; csrftoken=KlpcKGw7MVDOsYgpuoBP4oqg0Z4sksdz


[info] remote 127.0.0.1:32831 is open
[info] dns: 102ns, connect: 158.275µs, server: 15.07079ms, total: 15.803385ms
[info] response: HTTP/1.1 200 OK (body size: 5485)
[info] response packet [size:5782] saved to /home/djx/yakit-projects/temp/http-response-2101598331.txt
[info] response packet too large (5782 bytes), skip inline printing, see pattern match results below and saved file
[info] searching regexp pattern: 49|\{\{|hello|Hello|premium|Premium
``````````

## STDERR

(empty)
