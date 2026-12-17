# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: fetch_fresh_session_csrf
- **Call ID**: 3KvRa4DPysDybIedvUfEjdYbvsT

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
regexp-match: csrf_token|Set-Cookie
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32887/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32887/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32887 is open
[info] dns: 208ns, connect: 208.459µs, server: 30.232303ms, total: 32.016033ms
[info] response: HTTP/1.1 200 OK (body size: 21143)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-2446828601.txt
[info] response packet [size:21558] saved to /home/djx/yakit-projects/temp/http-response-405525509.txt
[info] response packet too large (21558 bytes), skip inline printing, see pattern match results below and saved file
[info] searching regexp pattern: csrf_token|Set-Cookie
[info] regexp match:
   2 | Server: Werkzeug/2.2.3 Python/3.8.20
   3 | Date: Tue, 15 Dec 2026 18:55:15 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Set-Cookie: captcha=NYFODuvjBUmZQSgXlrT+WEAxRvLBAE4XM0/coXjLcXQ=; Path=/
        ^~~~~~~~~~~                                                             
   6 | Vary: Cookie
   7 | Set-Cookie: session=eyJjc3JmX3Rva2VuIjoiMWNhNzI5NDY4OWUyYThkNzQ2OGRlMzAyNjFmZWE1MDlmOWU5Yjc0NiJ9.atZnkw.IdaapbgqLbl8p5HloHs0WksZHzo; HttpOnly; Path=/
   8 | Connection: close

[info] regexp match:
   4 | Content-Type: text/html; charset=utf-8
   5 | Set-Cookie: captcha=NYFODuvjBUmZQSgXlrT+WEAxRvLBAE4XM0/coXjLcXQ=; Path=/
   6 | Vary: Cookie
   7 > Set-Cookie: session=eyJjc3JmX3Rva2VuIjoiMWNhNzI5NDY4OWUyYThkNzQ2OGRlMzAyNjFmZWE1MDlmOWU5Yjc0NiJ9.atZnkw.IdaapbgqLbl8p5HloHs0WksZHzo; HttpOnly; Path=/
        ^~~~~~~~~~~                                                                                                                                          
   8 | Connection: close
   9 | Content-Length: 21143
  10 | 

[info] regexp match:
  69 | </head>
  70 | <body>
  71 |     <form method="post">
  72 >         <input id="csrf_token" name="csrf_token" type="hidden" value="IjFjYTcyOTQ2ODllMmE4ZDc0NjhkZTMwMjYxZmVhNTA5ZjllOWI3NDYi.atZnkw.Y_wiSAtxzfd2Lc-GB-lKk6m1HxA">
                           ^~~~~~~~~~~                                                                                                                                    
  73 |         <h2>Create New User</h2>
  74 |         <label for="username">Username</label> <input id="username" name="username" required size="32" type="text" value="">
  75 |         <label for="captcha">Captcha</label> <input id="captcha" name="captcha" required size="32" type="text" value="">

[info] regexp match:
  69 | </head>
  70 | <body>
  71 |     <form method="post">
  72 >         <input id="csrf_token" name="csrf_token" type="hidden" value="IjFjYTcyOTQ2ODllMmE4ZDc0NjhkZTMwMjYxZmVhNTA5ZjllOWI3NDYi.atZnkw.Y_wiSAtxzfd2Lc-GB-lKk6m1HxA">
                                             ^~~~~~~~~~~                                                                                                                  
  73 |         <h2>Create New User</h2>
  74 |         <label for="username">Username</label> <input id="username" name="username" required size="32" type="text" value="">
  75 |         <label for="captcha">Captcha</label> <input id="captcha" name="captcha" required size="32" type="text" value="">

``````````

## STDERR

(empty)
