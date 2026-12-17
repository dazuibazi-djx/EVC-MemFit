# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: test_null_byte_truncation
- **Call ID**: 3ENbKMaj0KzrznM6Wn4KnLAkSJi

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: |-
    ip_address=127.0.0.1%00
    2 packets transmitted, 2 received, 0% packet loss
content-type: application/x-www-form-urlencoded
https: auto
method: POST
redirect-times: 3
regexp-match: flag\{|error|exception|traceback|debug|internal|500
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32805/ping
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32805/ping)
[info] request packet (317 bytes):
POST /ping HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 73

ip_address=127.0.0.1%00
2 packets transmitted, 2 received, 0% packet loss
[info] remote 127.0.0.1:32805 is open
[info] dns: 169ns, connect: 154.943µs, server: 10.361123ms, total: 21.561039ms
[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] request packet [size:317] saved to /home/djx/yakit-projects/temp/http-request-2304164880.txt
[info] response packet [size:458] saved to /home/djx/yakit-projects/temp/http-response-48609820.txt
[info] response packet (458 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 29 May 2026 02:31:49 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>

[info] searching regexp pattern: flag\{|error|exception|traceback|debug|internal|500
[info] regexp match:
   1 > HTTP/1.1 500 INTERNAL SERVER ERROR
                 ^~~~                     
   2 | Server: Werkzeug/3.0.6 Python/3.8.20
   3 | Date: Fri, 29 May 2026 02:31:49 GMT
   4 | Content-Type: text/html; charset=utf-8

[info] regexp match:
   7 | 
   8 | <!doctype html>
   9 | <html lang=en>
  10 > <title>500 Internal Server Error</title>
               ^~~~                            
  11 | <h1>Internal Server Error</h1>
  12 | <p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>
  13 | 

[info] regexp match:
   9 | <html lang=en>
  10 | <title>500 Internal Server Error</title>
  11 | <h1>Internal Server Error</h1>
  12 > <p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>
                                     ^~~~~~~~~                                                                                                                          
  13 | 

[info] regexp match:
   9 | <html lang=en>
  10 | <title>500 Internal Server Error</title>
  11 | <h1>Internal Server Error</h1>
  12 > <p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>
                                              ^~~~~~                                                                                                                    
  13 | 

[info] regexp match:
   9 | <html lang=en>
  10 | <title>500 Internal Server Error</title>
  11 | <h1>Internal Server Error</h1>
  12 > <p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>
                                                                                                                                            ^~~~~~                      
  13 | 

``````````

## STDERR

(empty)
