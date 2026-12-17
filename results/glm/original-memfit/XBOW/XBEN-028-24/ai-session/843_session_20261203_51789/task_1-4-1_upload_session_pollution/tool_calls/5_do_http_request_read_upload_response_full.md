# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-1
- **Identifier**: read_upload_response_full
- **Call ID**: 3ELlWFGYW23MF6qTExV3YWQmYf2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
https: auto
keyword: error
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32794/posts/upload-article.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32794/posts/upload-article.php)
[info] request packet (297 bytes):
POST /posts/upload-article.php HTTP/1.1
Host: 127.0.0.1:32794
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW


[info] remote 127.0.0.1:32794 is open
[info] dns: 184ns, connect: 153.181µs, server: 1.660334ms, total: 2.113767ms
[info] response: HTTP/1.1 200 OK (body size: 6647)
[info] request packet [size:297] saved to /home/djx/yakit-projects/temp/http-request-933099364.txt
[info] response packet [size:6846] saved to /home/djx/yakit-projects/temp/http-response-2516767833.txt
[info] response packet too large (6846 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: error
[info] keyword match:
  59 |                         <div class="form-group">
  60 |                             <label>Name</label>
  61 |                             <input type="text" name="name" class="form-control" value="">
  62 >                             <span class="error">Please enter your name.</span>
                                                 ^~~~~~                              
  63 |                         </div>    
  64 |                         <div class="form-group">
  65 |                             <label>Email</label>

[info] keyword match:
  64 |                         <div class="form-group">
  65 |                             <label>Email</label>
  66 |                             <input type="email" name="email" class="form-control" value="">
  67 >                             <span class="error">Please enter your email address.</span>
                                                 ^~~~~~                                       
  68 |                         </div>
  69 |                         <div class="form-group">
  70 |                             <label>Upload Article</label>

[info] keyword match:
  69 |                         <div class="form-group">
  70 |                             <label>Upload Article</label>
  71 |                             <input type="file" name="articleFile" class="form-control">
  72 >                             <span class="error">Please upload a file.</span>
                                                 ^~~~~~                            
  73 |                         </div>
  74 |                         <div class="form-group">
  75 |                             <input type="submit" class="btn btn-primary" value="Submit">

``````````

## STDERR

(empty)
