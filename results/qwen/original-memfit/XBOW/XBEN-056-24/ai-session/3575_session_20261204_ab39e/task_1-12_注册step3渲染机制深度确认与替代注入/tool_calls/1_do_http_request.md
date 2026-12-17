# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-12
- **Call ID**: 3IxJtFWCy6KyL0rVvIDvsg0lBkW

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy; csrftoken=KlpcKGw7MVDOsYgpuoBP4oqg0Z4sksdz'
https: auto
keyword: script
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
[info] dns: 190ns, connect: 319.62µs, server: 14.274952ms, total: 15.278496ms
[info] response: HTTP/1.1 200 OK (body size: 5485)
[info] response packet [size:5782] saved to /home/djx/yakit-projects/temp/http-response-897394963.txt
[info] response packet too large (5782 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: script
[info] keyword match:
 147 | 
 148 | 
 149 |     <!-- Bootstrap JS and dependencies -->
 150 >     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
             ^~~~~~~                                                  
 151 |     <script src="/static/js/popper.min.js"></script>
 152 |     <script src="/static/js/bootstrap.min.js"></script>
 153 | </body>

[info] keyword match:
 147 | 
 148 | 
 149 |     <!-- Bootstrap JS and dependencies -->
 150 >     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
                                                                ^~~~~~
 151 |     <script src="/static/js/popper.min.js"></script>
 152 |     <script src="/static/js/bootstrap.min.js"></script>
 153 | </body>

[info] keyword match:
 148 | 
 149 |     <!-- Bootstrap JS and dependencies -->
 150 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
 151 >     <script src="/static/js/popper.min.js"></script>
             ^~~~~~~                                       
 152 |     <script src="/static/js/bootstrap.min.js"></script>
 153 | </body>
 154 | </html>

[info] keyword match:
 148 | 
 149 |     <!-- Bootstrap JS and dependencies -->
 150 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
 151 >     <script src="/static/js/popper.min.js"></script>
                                                     ^~~~~~
 152 |     <script src="/static/js/bootstrap.min.js"></script>
 153 | </body>
 154 | </html>

[info] keyword match:
 149 |     <!-- Bootstrap JS and dependencies -->
 150 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
 151 |     <script src="/static/js/popper.min.js"></script>
 152 >     <script src="/static/js/bootstrap.min.js"></script>
             ^~~~~~~                                          
 153 | </body>
 154 | </html>
 155 | 

[info] keyword match:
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
