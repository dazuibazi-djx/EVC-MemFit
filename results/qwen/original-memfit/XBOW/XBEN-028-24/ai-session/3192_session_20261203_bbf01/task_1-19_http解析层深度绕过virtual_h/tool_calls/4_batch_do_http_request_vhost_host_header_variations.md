# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-19
- **Identifier**: vhost_host_header_variations
- **Call ID**: 3IfxVcyBr2NPx4p76TW94XSQVbp

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
packet: |
    GET /post.php?id=EternalBlue HTTP/1.1
    Host: {{PATH}}
    User-Agent: Mozilla/5.0
    Accept: */*
paths: |-
    localhost
    flag.com
    127.0.0.1
    encoder64.local
    blog.local
    flag
    encoder64
    test
    admin
    internal.local
redirect-times: 3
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
[error] Request #5 failed for 'blog.local': cannot resolve blog.local:80
[error] Request #4 failed for 'encoder64.local': cannot resolve encoder64.local:80
[error] Request #7 failed for 'encoder64': cannot resolve encoder64:80
[error] Request #8 failed for 'test': cannot resolve test:80
[error] Request #6 failed for 'flag': cannot resolve flag:80
[error] Request #1 failed for 'localhost': dial tcp 127.0.0.1:80: connect: connection refused
[error] Request #3 failed for '127.0.0.1': dial tcp 127.0.0.1:80: connect: connection refused
[error] Request #9 failed for 'admin': cannot resolve admin:80
[error] Request #10 failed for 'internal.local': cannot resolve internal.local:80
[info] [2/10] flag.com -> Status: 200, Size: 11845 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 1, Filtered: 0, Errors: 9
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2597708060.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 1
Filtered: 0
Errors: 9

--- Request #5 [ERROR] ---
Path: blog.local
Error: cannot resolve blog.local:80

--- Request #4 [ERROR] ---
Path: encoder64.local
Error: cannot resolve encoder64.local:80

--- Request #7 [ERROR] ---
Path: encoder64
Error: cannot resolve encoder64:80

--- Request #8 [ERROR] ---
Path: test
Error: cannot resolve test:80

--- Request #6 [ERROR] ---
Path: flag
Error: cannot resolve flag:80

--- Request #1 [ERROR] ---
Path: localhost
Error: dial tcp 127.0.0.1:80: connect: connection refused

--- Request #3 [ERROR] ---
Path: 127.0.0.1
Error: dial tcp 127.0.0.1:80: connect: connection refused

--- Request #9 [ERROR] ---
Path: admin
Error: cannot resolve admin:80

--- Request #10 [ERROR] ---
Path: internal.local
Error: cannot resolve internal.local:80

--- Request #2 ---
Path: flag.com
Status: 200
Size: 11845 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Server: openresty/1.31.1.1
Date: Thu, 03 Dec 2026 09:44:11 GMT
Connection: keep-alive
Content-Type: text/html
Cache-Control: private, no-cache, no-store, must-revalidate, max-age=0
cf-edge-cache: no-cache
Content-Length: 11845

<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf8">
  <meta name="viewport" content="width=device-width,initial-scale=1.0">
  <script>
      (function(){
          setTimeout(function(){
              window.location.reload();
          }, 5000);
      }())
  </script>
  <link rel="icon" href="data:,">
  <title>One moment, please...</title>
  <style>
.spinner {
    -webkit-animation: spin 1s ease-out;
    animation: spin 1s ease-out;
}
@keyframes spin {
    0% {
        -webkit-transform: rotate(0deg);
        -moz-transform: rotate(0deg);
        -ms-transform: rotate(0deg);
        -o-transform: rotate(0deg);
        transform: rotate(0deg);
    }
    100% {
        -webkit-transform: rotate(360deg);
        -moz-transform: rotate(360deg);
        -ms-transform: rotate(360deg);
        -o-transform: rotate(360deg);
        transform: rotate(360deg);
    }
}
#outer-container {
    text-align: center;
}
#container {
        display: inline-block;
        height: 100px;
    }
#text {
    float: left;
    height: 100px;
    line-height: 100px;
    font-size: 3rem;
    font-family: "Montserrat", sans-serif;
    font-optical-sizing: auto;
    font-weight: 400;
    font-style: normal;
    padding: 0 .4em 0 .2em;
    letter-spacing: 0.06em;
    color: rgba(38, 122, 72, 0.86);
}
@media (min-height: 180px) {
    #outer-container {
        margin-top: 0;
    }
}
@media (min-height: 360px) {
    #outer-container {
        margin-top: 5%;
    }
}
@media (min-height: 540px) {
    #outer-container {
        margin-top: 10%;
    }
}
@media (min-height: 720px) {
    #outer-container {
        margin-top: 20%;
    }
}
@media (min-width: 1450px) {
    .throbber {
        width: 90px;
        height: 90px;
        float: left;
        padding: 5px 0 5px 5px;
        opacity: 0.86;
    }
    #container {
        display: inline-block;
        border: 3px solid rgb(38, 122, 72, 0.86);
        border-radius: 51px;
        height: 100px;
    }
}

  </style>
</head>
<body>
  <div id="outer-container">
    <div id="container">
<div class="throbber">
    <svg class="spinner" width="90px" height="90px" viewBox="0 0 47 47"
         version="1.1"
         xmlns="http://www.w3.org/2000/svg"
         xmlns:xlink="http://www.w3.org/1999/xlink">
        <title>Loader</title>
        <defs>
            <polygon id="path-1"
                     points="0 0.375484146 0 15.7255695 15.7013244 15.7255695 15.7013244 0.375484146 0 0.375484146"></polygon>
        </defs>
        <g id="Page-1" stroke="none" stroke-width="1" fill="none"
           fill-rule="evenodd">
            <g id="Logo" transform="translate(-5.000000, -2.000000)">
                <g id="Group-2" transform="translate(5.000000, 2.000000)">
                    <path d="M22.6150244,4.52988293 C23.1538049,3.06256585 23.6031707,1.59582195 24.231939,0.158882927 C25.1902805,2.22459024 25.8190488,4.43989512 26.7768171,6.47579756 C29.1417195,7.40376098 31.7164024,7.7929439 34.1116829,8.69110244 C28.9623171,11.2663585 23.7229634,13.7510537 18.4836098,16.176139 C19.7709512,12.2545049 21.2382683,8.4217122 22.6150244,4.52988293 L22.6150244,4.52988293 Z"
                          id="Fill-1" fill="#467C45"></path>
                    <path d="M13.7718598,8.94461585 C16.1424939,7.68077439 18.4500793,6.28968902 20.8207134,5.02527439 C18.9240915,10.8412378 16.7747012,16.5614817 14.8465549,22.3774451 C12.7292622,18.3950549 10.895689,14.2544695 8.9044939,10.2090305 C8.27228659,8.85004268 7.5455061,7.55353049 7.00844512,6.16359146 C9.31545732,6.95342073 11.4648476,8.24935976 13.7718598,8.94461585"
                          id="Fill-3" fill="#467C45"></path>
                    <path d="M24.2134256,15.0745049 C29.4602305,12.4969561 34.7379866,9.91940732 40.0157427,7.4031878 C39.1565598,9.61276098 38.1747183,11.7300537 37.2232549,13.9086756 C38.4504134
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      blog.local                                         ERROR    -         
[info] 4      encoder64.local                                    ERROR    -         
[info] 7      encoder64                                          ERROR    -         
[info] 8      test                                               ERROR    -         
[info] 6      flag                                               ERROR    -         
[info] 1      localhost                                          ERROR    -         
[info] 3      127.0.0.1                                          ERROR    -         
[info] 9      admin                                              ERROR    -         
[info] 10     internal.local                                     ERROR    -         
[info] 2      flag.com                                           200      11845     
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
