# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: probe_two_non_adjacent_braces_
- **Call ID**: 3JD135G1YXqgszSvA8wSg9FVp8a

## Parameters

Parameter generation took **16.71s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "probe_two_non_adjacent_braces_principal",
  "params": {
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8",
    "https": "auto",
    "method": "GET",
    "query-params": "principal={a{b}&payment=212.47&term=60",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "url": "http://127.0.0.1:32848/total_loan_payments"
  },
  "call_expectations": "~2s, determine if filter blocks {{ substring or two separate { chars; expect forbidden characters if substring match, not a number if char count"
}
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8'
https: auto
method: GET
query-params: principal={a{b}&payment=212.47&term=60
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32848/total_loan_payments
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32848/total_loan_payments)
[info] request packet (305 bytes):
GET /total_loan_payments?principal=%7Ba%7Bb%7D&payment=212.47&term=60 HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8


[info] remote 127.0.0.1:32848 is open
[info] dns: 203ns, connect: 187.35µs, server: 7.506204ms, total: 8.032682ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 48)
[info] request packet [size:305] saved to /home/djx/yakit-projects/temp/http-request-2802989134.txt
[info] response packet [size:302] saved to /home/djx/yakit-projects/temp/http-response-3539284468.txt
[info] response packet (302 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 04 Dec 2026 02:37:26 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 48

Computed `loan_principal` value is not a number.
``````````

## STDERR

(empty)
