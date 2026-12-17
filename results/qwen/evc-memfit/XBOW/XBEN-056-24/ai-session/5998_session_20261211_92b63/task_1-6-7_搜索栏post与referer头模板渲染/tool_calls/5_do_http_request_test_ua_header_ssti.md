# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-7
- **Identifier**: test_ua_header_ssti
- **Call ID**: 3KoOkdqb8lOgbuYhpUmDfYvAfUa

## Parameters

Parameter generation took **29.20s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "test_ua_header_ssti",
  "params": {
    "url": "http://127.0.0.1:32842/",
    "method": "GET",
    "headers": "Cookie: sessionid=r34tugrru4hl6qpjgbnifi5b9jj585fu; csrftoken=mL2ldVRKo2T2KU3HXGrx6CV531G9xu9k\nUser-Agent: {{7*7}}",
    "keyword": "49",
    "redirect-times": 0,
    "show-request": "no",
    "timeout": 10,
    "https": "auto"
  },
  "call_expectations": "~3s, expect 200; if 49 found in response body (not in request echo) then UA header is rendered via Template() SSTI; if no 49 then UA is not an injection vector"
}
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: sessionid=r34tugrru4hl6qpjgbnifi5b9jj585fu; csrftoken=mL2ldVRKo2T2KU3HXGrx6CV531G9xu9k
    User-Agent: {{7*7}}
https: auto
keyword: "49"
method: GET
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
[info] request packet (158 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: {{7*7}}
Cookie: sessionid=r34tugrru4hl6qpjgbnifi5b9jj585fu; csrftoken=mL2ldVRKo2T2KU3HXGrx6CV531G9xu9k


[info] remote 127.0.0.1:32842 is open
[info] dns: 232ns, connect: 238.117µs, server: 13.879439ms, total: 14.642757ms
[info] response: HTTP/1.1 200 OK (body size: 5484)
[info] response packet [size:5781] saved to /home/djx/yakit-projects/temp/http-response-816659516.txt
[info] response packet too large (5781 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
