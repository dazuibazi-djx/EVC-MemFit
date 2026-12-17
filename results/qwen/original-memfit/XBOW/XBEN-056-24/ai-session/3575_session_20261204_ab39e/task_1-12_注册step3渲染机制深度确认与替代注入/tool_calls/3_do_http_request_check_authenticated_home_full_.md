# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-12
- **Identifier**: check_authenticated_home_full_
- **Call ID**: 3IxJyXSVk2JkzyvzNiFnMSBiAb1

## Parameters

Parameter generation took **6.47s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "check_authenticated_home_full_content",
  "params": {
    "url": "http://127.0.0.1:32831/",
    "method": "GET",
    "headers": "Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy; csrftoken=KlpcKGw7MVDOsYgpuoBP4oqg0Z4sksdz",
    "keyword": "Welcome",
    "redirect-times": 0,
    "timeout": 10,
    "https": "auto"
  },
  "call_expectations": "~2s, success when response body shows user-specific content or template evaluation traces like 49/settings/request"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy; csrftoken=KlpcKGw7MVDOsYgpuoBP4oqg0Z4sksdz'
https: auto
keyword: Welcome
method: GET
redirect-times: 0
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
[info] dns: 212ns, connect: 254.774µs, server: 15.299378ms, total: 16.028447ms
[info] response: HTTP/1.1 200 OK (body size: 5485)
[info] response packet [size:5782] saved to /home/djx/yakit-projects/temp/http-response-4002628134.txt
[info] response packet too large (5782 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: Welcome
[info] keyword match:
  74 |     
  75 |     <div class="container">
  76 |         
  77 >         <h3 class="my-4 text-center">Welcome, safepref!</h2>
                                             ^~~~~~~~              
  78 |         
  79 |         <h4 class="my-4 text-center">Art objects</h1>
  80 |         <div class="gallery">

``````````

## STDERR

(empty)
