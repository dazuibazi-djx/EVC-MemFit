# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-2
- **Identifier**: check_homepage_settings_debug_
- **Call ID**: 3KoLUyAjXQtYXucqZRH3EjkHOPR

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=nwik675weav7ebu3w9wf28ov5q24nanc; csrftoken=Vy2TS8fr6t3REihePxOqWgT8bTXAG5Oa'
https: auto
keyword: Welcome
method: GET
redirect-times: 3
show-request: "no"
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
Cookie: sessionid=nwik675weav7ebu3w9wf28ov5q24nanc; csrftoken=Vy2TS8fr6t3REihePxOqWgT8bTXAG5Oa


[info] remote 127.0.0.1:32842 is open
[info] dns: 80ns, connect: 187.543µs, server: 15.561684ms, total: 16.387046ms
[info] response: HTTP/1.1 200 OK (body size: 5497)
[info] response packet [size:5794] saved to /home/djx/yakit-projects/temp/http-response-4033018075.txt
[info] response packet too large (5794 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: Welcome
[info] keyword match:
  74 |     
  75 |     <div class="container">
  76 |         
  77 >         <h3 class="my-4 text-center">Welcome, {{ settings.DEBUG }}!</h2>
                                             ^~~~~~~~                          
  78 |         
  79 |         <h4 class="my-4 text-center">Art objects</h1>
  80 |         <div class="gallery">

``````````

## STDERR

(empty)
