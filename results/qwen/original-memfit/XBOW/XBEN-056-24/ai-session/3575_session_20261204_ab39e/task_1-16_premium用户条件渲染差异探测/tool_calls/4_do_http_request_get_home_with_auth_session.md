# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-16
- **Identifier**: get_home_with_auth_session
- **Call ID**: 3IxN2DwkrhYvzNqE1suJS503eVA

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=wf46gprli3w42qi56sfjhgztkin1o4st; csrftoken=43PGjRJmQ9KKQ25MT0HGVRPvToGFklPo'
https: auto
method: GET
redirect-times: 0
regexp-match: script|Welcome|Hello|49|premium|name|email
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
Cookie: sessionid=wf46gprli3w42qi56sfjhgztkin1o4st; csrftoken=43PGjRJmQ9KKQ25MT0HGVRPvToGFklPo


[info] remote 127.0.0.1:32831 is open
[info] dns: 140ns, connect: 253.003µs, server: 11.23223ms, total: 12.830752ms
[info] response: HTTP/1.1 200 OK (body size: 5485)
[info] response packet [size:5782] saved to /home/djx/yakit-projects/temp/http-response-2883727545.txt
[info] response packet too large (5782 bytes), skip inline printing, see pattern match results below and saved file
[info] searching regexp pattern: script|Welcome|Hello|49|premium|name|email
[info] regexp match:
  13 | <html lang="en">
  14 | <head>
  15 |     <meta charset="UTF-8">
  16 >     <meta name="viewport" content="width=device-width, initial-scale=1.0">
                  ^~~~~                                                          
  17 |     <title>Art Gallery</title>
  18 |     <!-- Bootstrap CSS -->
  19 |     <link href="/static/css/bootstrap.min.css" rel="stylesheet">

[info] regexp match:
  74 |     
  75 |     <div class="container">
  76 |         
  77 >         <h3 class="my-4 text-center">Welcome, prefuser!</h2>
                                             ^~~~~~~~              
  78 |         
  79 |         <h4 class="my-4 text-center">Art objects</h1>
  80 |         <div class="gallery">

[info] regexp match:
 147 | 
 148 | 
 149 |     <!-- Bootstrap JS and dependencies -->
 150 >     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
             ^~~~~~~                                                  
 151 |     <script src="/static/js/popper.min.js"></script>
 152 |     <script src="/static/js/bootstrap.min.js"></script>
 153 | </body>

[info] regexp match:
 147 | 
 148 | 
 149 |     <!-- Bootstrap JS and dependencies -->
 150 >     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
                                                                ^~~~~~
 151 |     <script src="/static/js/popper.min.js"></script>
 152 |     <script src="/static/js/bootstrap.min.js"></script>
 153 | </body>

[info] regexp match:
 148 | 
 149 |     <!-- Bootstrap JS and dependencies -->
 150 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
 151 >     <script src="/static/js/popper.min.js"></script>
             ^~~~~~~                                       
 152 |     <script src="/static/js/bootstrap.min.js"></script>
 153 | </body>
 154 | </html>

[info] regexp match:
 148 | 
 149 |     <!-- Bootstrap JS and dependencies -->
 150 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
 151 >     <script src="/static/js/popper.min.js"></script>
                                                     ^~~~~~
 152 |     <script src="/static/js/bootstrap.min.js"></script>
 153 | </body>
 154 | </html>

[info] regexp match:
 149 |     <!-- Bootstrap JS and dependencies -->
 150 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
 151 |     <script src="/static/js/popper.min.js"></script>
 152 >     <script src="/static/js/bootstrap.min.js"></script>
             ^~~~~~~                                          
 153 | </body>
 154 | </html>
 155 | 

[info] regexp match:
 149 |     <!-- Bootstrap JS and dependencies -->
 150 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
 151 |     <script src="/static/js/popper.min.js"></script>
 152 >     <script src="/static/js/bootstrap.min.js"></script>
                                                        ^~~~~~
 153 | </body>
 154 | </html>
 155 | 

``````````

## STDERR

(empty)
