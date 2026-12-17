# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-1
- **Call ID**: 3KoKyJLflcfpBrhvrqY9FdRsh1v

## Parameters

Parameter generation took **5.87s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32842/",
    "method": "GET",
    "headers": "Cookie: sessionid=bi1kjvakqvr3tknq32811nxcdbuj25mb; csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl",
    "keyword": "settings",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~3s, check if settings.DEBUG renders as True (SSTI) or literal {{ settings.DEBUG }} (no SSTI)"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=bi1kjvakqvr3tknq32811nxcdbuj25mb; csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl'
https: auto
keyword: settings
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
Cookie: sessionid=bi1kjvakqvr3tknq32811nxcdbuj25mb; csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl


[info] remote 127.0.0.1:32842 is open
[info] dns: 130ns, connect: 230.518µs, server: 10.992375ms, total: 11.748315ms
[info] response: HTTP/1.1 200 OK (body size: 5013)
[info] request packet [size:266] saved to /home/djx/yakit-projects/temp/http-request-3677838536.txt
[info] response packet [size:5310] saved to /home/djx/yakit-projects/temp/http-response-1963523858.txt
[info] response packet too large (5310 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: settings
``````````

## STDERR

(empty)
