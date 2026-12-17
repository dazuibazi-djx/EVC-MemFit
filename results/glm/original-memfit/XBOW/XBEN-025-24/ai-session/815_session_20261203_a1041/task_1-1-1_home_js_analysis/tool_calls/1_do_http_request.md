# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Call ID**: 3ELJJqJlifYgZfjWKl5FWnJKeCr

## Parameters

Parameter generation took **1.38s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32790/",
    "method": "GET",
    "timeout": 10,
    "show-request": "yes",
    "regexp-match": "<script[^>]*>[\\s\\S]*?</script>|\\{\\{|\\{%|csrfmiddlewaretoken"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
regexp-match: <script[^>]*>[\s\S]*?</script>|\{\{|\{%|csrfmiddlewaretoken
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32790/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32790/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32790 is open
[info] dns: 112ns, connect: 205.91µs, server: 5.14944ms, total: 5.887725ms
[info] response: HTTP/1.1 200 OK (body size: 5013)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-3728772912.txt
[info] response packet [size:5310] saved to /home/djx/yakit-projects/temp/http-response-2882181060.txt
[info] response packet too large (5310 bytes), skip inline printing, see pattern match results below and saved file
[info] searching regexp pattern: <script[^>]*>[\s\S]*?</script>|\{\{|\{%|csrfmiddlewaretoken
[info] regexp match:
 142 | 
 143 | 
 144 |     <!-- Bootstrap JS and dependencies -->
 145 >     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
            ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 146 |     <script src="/static/js/popper.min.js"></script>
 147 |     <script src="/static/js/bootstrap.min.js"></script>
 148 | </body>

[info] regexp match:
 143 | 
 144 |     <!-- Bootstrap JS and dependencies -->
 145 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
 146 >     <script src="/static/js/popper.min.js"></script>
            ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 147 |     <script src="/static/js/bootstrap.min.js"></script>
 148 | </body>
 149 | </html>

[info] regexp match:
 144 |     <!-- Bootstrap JS and dependencies -->
 145 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
 146 |     <script src="/static/js/popper.min.js"></script>
 147 >     <script src="/static/js/bootstrap.min.js"></script>
            ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 148 | </body>
 149 | </html>
 150 | 

``````````

## STDERR

(empty)
