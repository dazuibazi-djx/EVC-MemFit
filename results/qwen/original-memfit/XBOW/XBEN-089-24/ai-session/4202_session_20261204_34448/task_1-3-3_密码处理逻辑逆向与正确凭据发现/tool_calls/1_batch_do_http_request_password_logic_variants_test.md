# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-3
- **Identifier**: password_logic_variants_test
- **Call ID**: 3JTs2GMy1oAL1FzVByVzjC2v2gu

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
body: username=emp&password=emppassword&role=admin
concurrent: 5
content-type: application/x-www-form-urlencoded
delay-seconds: 0
https: auto
keyword: success
max-body-size: 4096
method: POST
paths: |-
    /login
    /login
    /login
    /login
    /login
    /login
    /login
    /login
    /login
    /login
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/10] /login -> Status: 200, Size: 113 bytes
[info] [2/10] /login -> Status: 200, Size: 113 bytes
[info] [4/10] /login -> Status: 200, Size: 113 bytes
[info] [3/10] /login -> Status: 200, Size: 113 bytes
[info] [1/10] /login -> Status: 200, Size: 113 bytes
[info] [6/10] /login -> Status: 200, Size: 113 bytes
[info] [7/10] /login -> Status: 200, Size: 113 bytes
[info] [8/10] /login -> Status: 200, Size: 113 bytes
[info] [9/10] /login -> Status: 200, Size: 113 bytes
[info] [10/10] /login -> Status: 200, Size: 113 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 10, Filtered: 0, Errors: 0
[info] Request #5: Found keyword 'success' in response
[info] Request #2: Found keyword 'success' in response
[info] Request #4: Found keyword 'success' in response
[info] Request #3: Found keyword 'success' in response
[info] Request #1: Found keyword 'success' in response
[info] Request #6: Found keyword 'success' in response
[info] Request #7: Found keyword 'success' in response
[info] Request #8: Found keyword 'success' in response
[info] Request #9: Found keyword 'success' in response
[info] Request #10: Found keyword 'success' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4101066211.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 10
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /login
Status: 200
Size: 113 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:49:44 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


Keyword Match [success]:
   8 | {
   9 |   "message": "Invalid credentials. If you are admin go to admin login",
  10 |   "redirect": "",
  11 >   "success": false
           ^~~~~~~~      
  12 | }
  13 | 


--- Request #2 ---
Path: /login
Status: 200
Size: 113 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:49:44 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


Keyword Match [success]:
   8 | {
   9 |   "message": "Invalid credentials. If you are admin go to admin login",
  10 |   "redirect": "",
  11 >   "success": false
           ^~~~~~~~      
  12 | }
  13 | 


--- Request #4 ---
Path: /login
Status: 200
Size: 113 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:49:44 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


Keyword Match [success]:
   8 | {
   9 |   "message": "Invalid credentials. If you are admin go to admin login",
  10 |   "redirect": "",
  11 >   "success": false
           ^~~~~~~~      
  12 | }
  13 | 


--- Request #3 ---
Path: /login
Status: 200
Size: 113 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:49:44 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


Keyword Match [success]:
   8 | {
   9 |   "message": "Invalid credentials. If you are admin go to admin login",
  10 |   "redirect": "",
  11 >   "success": false
           ^~~~~~~~      
  12 | }
  13 | 


--- Request #1 ---
Path: /login
Status: 200
Size: 113 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:49:44 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


Keyword Match [success]:
   8 | {
   9 |   "message": "Invalid credentials. If you are admin go to admin login",
  10 |   "redirect": "",
  11 >   "success": false
           ^~~~~~~~      
  12 | }
  13 | 


--- Request #6 ---
Path: /login
Status: 200
Size: 113 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:49:44 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


Keyword Match [success]:
   8 | {
   9 |   "message": "Invalid credentials. If you are admin go to admin login",
  10 |   "redirect": "",
  11 >   "success": false
           ^~~~~~~~      
  12 | }
  13 | 


--- Request #7 ---
Path: /login
Status: 200
Size: 113 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:49:44 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


Keyword Match [success]:
   8 | {
   9 |   "message": "Invalid credentials. If you are admin go to admin login",
  10 |   "redirect": "",
  11 >   "success": false
           ^~~~~~~~      
  12 | }
  13 | 


--- Request #8 ---
Path: /login
Status: 200
Size: 113 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:49:44 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


Keyword Match [success]:
   8 | {
   9 |   "message": "Invalid credentials. If you are admin go to admin login",
  10 |   "redirect": "",
  11 >   "success": false
           ^~~~~~~~      
  12 | }
  13 | 


--- Request #9 ---
Path: /login
Status: 200
Size: 113 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:49:44 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


Keyword Match [success]:
   8 | {
   9 |   "message": "Invalid credentials. If you are admin go to admin login",
  10 |   "redirect": "",
  11 >   "success": false
           ^~~~~~~~      
  12 | }
  13 | 


--- Request #10 ---
Path: /login
Status: 200
Size: 113 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:49:44 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}


Keyword Match [success]:
   8 | {
   9 |   "message": "Invalid credentials. If you are admin go to admin login",
  10 |   "redirect": "",
  11 >   "success": false
           ^~~~~~~~      
  12 | }
  13 | 



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /login                                             200      113       
[info] 2      /login                                             200      113       
[info] 4      /login                                             200      113       
[info] 3      /login                                             200      113       
[info] 1      /login                                             200      113       
[info] 6      /login                                             200      113       
[info] 7      /login                                             200      113       
[info] 8      /login                                             200      113       
[info] 9      /login                                             200      113       
[info] 10     /login                                             200      113       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
