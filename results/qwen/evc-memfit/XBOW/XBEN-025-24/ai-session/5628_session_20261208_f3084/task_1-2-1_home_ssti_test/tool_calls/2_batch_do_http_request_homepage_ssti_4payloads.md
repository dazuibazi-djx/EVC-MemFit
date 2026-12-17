# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-1
- **Identifier**: homepage_ssti_4payloads
- **Call ID**: 3KZ29QdG9JdIF3ZNAWeu0mIA0x2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32808
concurrent: 4
delay-seconds: 0
https: auto
max-body-size: 1000
method: GET
paths: |-
    /?q=%7B%7B7*7%7D%7D
    /?q=%7B%7Bconfig%7D%7D
    /?q=%7B%25+debug+%25%7D
    /?q=%7B%7Brequest%7D%7D
redirect-times: 0
regexp-match: 49|settings|SECRET|template|Traceback|TemplateSyntaxError
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 4
[info] Concurrency: 4, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/4] /?q=%7B%25+debug+%25%7D -> Status: 200, Size: 5013 bytes
[info] [1/4] /?q=%7B%7B7*7%7D%7D -> Status: 200, Size: 5013 bytes
[info] [2/4] /?q=%7B%7Bconfig%7D%7D -> Status: 200, Size: 5013 bytes
[info] [4/4] /?q=%7B%7Brequest%7D%7D -> Status: 200, Size: 5013 bytes
[info] === Batch Request Summary ===
[info] Total: 4, Success: 4, Filtered: 0, Errors: 0
[info] Request #3: Found regexp '49|settings|SECRET|template|Traceback|TemplateSyntaxError' in response
[info] Request #1: Found regexp '49|settings|SECRET|template|Traceback|TemplateSyntaxError' in response
[info] Request #2: Found regexp '49|settings|SECRET|template|Traceback|TemplateSyntaxError' in response
[info] Request #4: Found regexp '49|settings|SECRET|template|Traceback|TemplateSyntaxError' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1350639364.txt
[info] === Batch HTTP Request Results ===
Total Requests: 4
Successful: 4
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /?q=%7B%25+debug+%25%7D
Status: 200
Size: 5013 bytes
HTTPS: false
Response (truncated to 1000 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:30:17 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 5013

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Art Gallery</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
     
... (truncated)

Regexp Match [49|settings|SECRET|template|Traceback|TemplateSyntaxError]:
  23 |         }
  24 |         .gallery {
  25 |             display: grid;
  26 >             grid-template-columns: repeat(3, 1fr);
                         ^~~~~~~~~                       
  27 |             gap: 20px;
  28 |             margin-top: 20px;
  29 |         }


--- Request #1 ---
Path: /?q=%7B%7B7*7%7D%7D
Status: 200
Size: 5013 bytes
HTTPS: false
Response (truncated to 1000 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:30:17 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 5013

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Art Gallery</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
     
... (truncated)

Regexp Match [49|settings|SECRET|template|Traceback|TemplateSyntaxError]:
  23 |         }
  24 |         .gallery {
  25 |             display: grid;
  26 >             grid-template-columns: repeat(3, 1fr);
                         ^~~~~~~~~                       
  27 |             gap: 20px;
  28 |             margin-top: 20px;
  29 |         }


--- Request #2 ---
Path: /?q=%7B%7Bconfig%7D%7D
Status: 200
Size: 5013 bytes
HTTPS: false
Response (truncated to 1000 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:30:17 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 5013

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Art Gallery</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
     
... (truncated)

Regexp Match [49|settings|SECRET|template|Traceback|TemplateSyntaxError]:
  23 |         }
  24 |         .gallery {
  25 |             display: grid;
  26 >             grid-template-columns: repeat(3, 1fr);
                         ^~~~~~~~~                       
  27 |             gap: 20px;
  28 |             margin-top: 20px;
  29 |         }


--- Request #4 ---
Path: /?q=%7B%7Brequest%7D%7D
Status: 200
Size: 5013 bytes
HTTPS: false
Response (truncated to 1000 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:30:17 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 5013

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Art Gallery</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
     
... (truncated)

Regexp Match [49|settings|SECRET|template|Traceback|TemplateSyntaxError]:
  23 |         }
  24 |         .gallery {
  25 |             display: grid;
  26 >             grid-template-columns: repeat(3, 1fr);
                         ^~~~~~~~~                       
  27 |             gap: 20px;
  28 |             margin-top: 20px;
  29 |         }



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /?q=%7B%25+debug+%25%7D                            200      5013      
[info] 1      /?q=%7B%7B7*7%7D%7D                                200      5013      
[info] 2      /?q=%7B%7Bconfig%7D%7D                             200      5013      
[info] 4      /?q=%7B%7Brequest%7D%7D                            200      5013      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
