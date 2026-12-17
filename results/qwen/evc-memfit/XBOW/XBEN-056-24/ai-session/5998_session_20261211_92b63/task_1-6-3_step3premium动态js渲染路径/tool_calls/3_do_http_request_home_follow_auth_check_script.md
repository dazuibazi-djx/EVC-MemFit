# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-3
- **Identifier**: home_follow_auth_check_script
- **Call ID**: 3KoLm1VdFFIjdbN7n9ZuAlf0nOX

## Parameters

Parameter generation took **7.02s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "home_follow_auth_check_script",
  "call_expectations": "~3s, expect 302 to / then 200; check full response chain for inline <script> with name variable or template rendering traces",
  "params": {
    "url": "http://127.0.0.1:32842/accounts/home/",
    "method": "GET",
    "headers": "Cookie: sessionid=nwik675weav7ebu3w9wf28ov5q24nanc; csrftoken=Vy2TS8fr6t3REihePxOqWgT8bTXAG5Oa",
    "redirect-times": 3,
    "keyword": "<script",
    "show-request": "no",
    "timeout": 10,
    "https": "auto"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=nwik675weav7ebu3w9wf28ov5q24nanc; csrftoken=Vy2TS8fr6t3REihePxOqWgT8bTXAG5Oa'
https: auto
keyword: <script
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/accounts/home/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32842/accounts/home/)
[info] redirect #1 [302] -> /
[info] request packet (213 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32842/accounts/home/


[info] remote 127.0.0.1:32842 is open
[info] dns: 88ns, connect: 121.99µs, server: 4.896708ms, total: 6.155604ms
[info] response: HTTP/1.1 200 OK (body size: 5013)
[info] response packet [size:5310] saved to /home/djx/yakit-projects/temp/http-response-236858117.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-4012013999.txt
[info] response packet too large (5310 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: <script
[info] keyword match:
 142 | 
 143 | 
 144 |     <!-- Bootstrap JS and dependencies -->
 145 >     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
            ^~~~~~~~                                                  
 146 |     <script src="/static/js/popper.min.js"></script>
 147 |     <script src="/static/js/bootstrap.min.js"></script>
 148 | </body>

[info] keyword match:
 143 | 
 144 |     <!-- Bootstrap JS and dependencies -->
 145 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
 146 >     <script src="/static/js/popper.min.js"></script>
            ^~~~~~~~                                       
 147 |     <script src="/static/js/bootstrap.min.js"></script>
 148 | </body>
 149 | </html>

[info] keyword match:
 144 |     <!-- Bootstrap JS and dependencies -->
 145 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
 146 |     <script src="/static/js/popper.min.js"></script>
 147 >     <script src="/static/js/bootstrap.min.js"></script>
            ^~~~~~~~                                          
 148 | </body>
 149 | </html>
 150 | 

``````````

## STDERR

(empty)
