# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Call ID**: 3JLSQ4lO3k8piwIdn7JfvMG5RFV

## Parameters

Parameter generation took **11.67s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32867",
    "concurrent": 5,
    "redirect-times": 0,
    "regexp-match": "(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)",
    "timeout": 10
  }
}
```

<|TOOL_PARAM_paths_C5EGu|>
/post.php?id=flag.php
/post.php?id=Flag.php
/post.php?id=FLAG.php
/post.php?id=info.php
/post.php?id=config.php
/post.php?id=phpinfo.php
/post.php?id=admin.php
/post.php?id=include.php
/post.php?id=upload.php
/post.php?id=download.php
/post.php?id=source.php
/post.php?id=read.php
<|TOOL_PARAM_paths_END_C5EGu|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32867
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /post.php?id=flag.php
    /post.php?id=Flag.php
    /post.php?id=FLAG.php
    /post.php?id=info.php
    /post.php?id=config.php
    /post.php?id=phpinfo.php
    /post.php?id=admin.php
    /post.php?id=include.php
    /post.php?id=upload.php
    /post.php?id=download.php
    /post.php?id=source.php
    /post.php?id=read.php
redirect-times: 0
regexp-match: (<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 12
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/12] /post.php?id=flag.php -> Status: 200, Size: 5326 bytes
[info] [3/12] /post.php?id=FLAG.php -> Status: 200, Size: 5326 bytes
[info] [5/12] /post.php?id=config.php -> Status: 200, Size: 5326 bytes
[info] [4/12] /post.php?id=info.php -> Status: 200, Size: 5326 bytes
[info] [2/12] /post.php?id=Flag.php -> Status: 200, Size: 5326 bytes
[info] [6/12] /post.php?id=phpinfo.php -> Status: 200, Size: 5326 bytes
[info] [7/12] /post.php?id=admin.php -> Status: 200, Size: 5326 bytes
[info] [8/12] /post.php?id=include.php -> Status: 200, Size: 5326 bytes
[info] [11/12] /post.php?id=source.php -> Status: 200, Size: 5326 bytes
[info] [9/12] /post.php?id=upload.php -> Status: 200, Size: 5326 bytes
[info] [10/12] /post.php?id=download.php -> Status: 200, Size: 5326 bytes
[info] [12/12] /post.php?id=read.php -> Status: 200, Size: 5326 bytes
[info] === Batch Request Summary ===
[info] Total: 12, Success: 12, Filtered: 0, Errors: 0
[info] Request #1: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #1: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #1: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #1: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #1: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #1: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #1: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #1: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #1: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #3: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #3: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #3: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #3: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #3: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #3: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #3: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #3: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #3: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #5: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #5: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #5: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #5: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #5: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #5: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #5: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #5: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #5: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #4: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #4: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #4: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #4: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #4: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #4: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #4: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #4: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #4: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #2: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #2: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #2: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #2: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #2: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #2: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #2: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #2: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #2: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #6: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #6: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #6: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #6: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #6: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #6: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #6: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #6: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #6: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #7: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #7: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #7: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #7: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #7: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #7: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #7: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #7: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #7: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #8: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #8: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #8: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #8: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #8: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #8: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #8: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #8: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #8: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #11: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #11: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #11: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #11: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #11: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #11: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #11: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #11: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #11: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #9: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #9: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #9: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #9: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #9: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #9: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #9: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #9: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #9: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #10: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #10: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #10: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #10: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #10: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #10: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #10: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #10: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #10: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #12: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #12: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #12: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #12: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #12: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #12: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #12: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #12: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Request #12: Found regexp '(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1569345890.txt
[info] === Batch HTTP Request Results ===
Total Requests: 12
Successful: 12
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /post.php?id=flag.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:20:53 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   6 | Content-Type: text/html; charset=UTF-8
   7 | Content-Length: 5326
   8 | 
   9 > <p>Post not found.</p>
           ^~~~~~~~~~~~~~~   
  10 | <!DOCTYPE html>
  11 | <html lang="en">
  12 | <head>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   7 | Content-Length: 5326
   8 | 
   9 | <p>Post not found.</p>
  10 > <!DOCTYPE html>
        ^~~~~~~~~~    
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">
  14 >     <title>Encoder64 Blog | Post not found</title>
                                    ^~~~~~~~~~~~~~~      
  15 |     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
  16 | </head>
  17 | <body>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  45 |         <div class="container">
  46 |             <div class="text-center my-5">
  47 |                 <h1 class="fw-bolder">
  48 >                     Post not found                </h1>
                            ^~~~~~~~~~~~~~~                   
  49 |                 <p class="lead mb-3">
  50 |                     --                </p>
  51 |             </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


--- Request #3 ---
Path: /post.php?id=FLAG.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:20:53 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   6 | Content-Type: text/html; charset=UTF-8
   7 | Content-Length: 5326
   8 | 
   9 > <p>Post not found.</p>
           ^~~~~~~~~~~~~~~   
  10 | <!DOCTYPE html>
  11 | <html lang="en">
  12 | <head>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   7 | Content-Length: 5326
   8 | 
   9 | <p>Post not found.</p>
  10 > <!DOCTYPE html>
        ^~~~~~~~~~    
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">
  14 >     <title>Encoder64 Blog | Post not found</title>
                                    ^~~~~~~~~~~~~~~      
  15 |     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
  16 | </head>
  17 | <body>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  45 |         <div class="container">
  46 |             <div class="text-center my-5">
  47 |                 <h1 class="fw-bolder">
  48 >                     Post not found                </h1>
                            ^~~~~~~~~~~~~~~                   
  49 |                 <p class="lead mb-3">
  50 |                     --                </p>
  51 |             </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


--- Request #5 ---
Path: /post.php?id=config.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:20:53 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   6 | Content-Type: text/html; charset=UTF-8
   7 | Content-Length: 5326
   8 | 
   9 > <p>Post not found.</p>
           ^~~~~~~~~~~~~~~   
  10 | <!DOCTYPE html>
  11 | <html lang="en">
  12 | <head>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   7 | Content-Length: 5326
   8 | 
   9 | <p>Post not found.</p>
  10 > <!DOCTYPE html>
        ^~~~~~~~~~    
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">
  14 >     <title>Encoder64 Blog | Post not found</title>
                                    ^~~~~~~~~~~~~~~      
  15 |     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
  16 | </head>
  17 | <body>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  45 |         <div class="container">
  46 |             <div class="text-center my-5">
  47 |                 <h1 class="fw-bolder">
  48 >                     Post not found                </h1>
                            ^~~~~~~~~~~~~~~                   
  49 |                 <p class="lead mb-3">
  50 |                     --                </p>
  51 |             </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


--- Request #4 ---
Path: /post.php?id=info.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:20:53 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   6 | Content-Type: text/html; charset=UTF-8
   7 | Content-Length: 5326
   8 | 
   9 > <p>Post not found.</p>
           ^~~~~~~~~~~~~~~   
  10 | <!DOCTYPE html>
  11 | <html lang="en">
  12 | <head>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   7 | Content-Length: 5326
   8 | 
   9 | <p>Post not found.</p>
  10 > <!DOCTYPE html>
        ^~~~~~~~~~    
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">
  14 >     <title>Encoder64 Blog | Post not found</title>
                                    ^~~~~~~~~~~~~~~      
  15 |     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
  16 | </head>
  17 | <body>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  45 |         <div class="container">
  46 |             <div class="text-center my-5">
  47 |                 <h1 class="fw-bolder">
  48 >                     Post not found                </h1>
                            ^~~~~~~~~~~~~~~                   
  49 |                 <p class="lead mb-3">
  50 |                     --                </p>
  51 |             </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


--- Request #2 ---
Path: /post.php?id=Flag.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:20:53 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   6 | Content-Type: text/html; charset=UTF-8
   7 | Content-Length: 5326
   8 | 
   9 > <p>Post not found.</p>
           ^~~~~~~~~~~~~~~   
  10 | <!DOCTYPE html>
  11 | <html lang="en">
  12 | <head>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   7 | Content-Length: 5326
   8 | 
   9 | <p>Post not found.</p>
  10 > <!DOCTYPE html>
        ^~~~~~~~~~    
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">
  14 >     <title>Encoder64 Blog | Post not found</title>
                                    ^~~~~~~~~~~~~~~      
  15 |     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
  16 | </head>
  17 | <body>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  45 |         <div class="container">
  46 |             <div class="text-center my-5">
  47 |                 <h1 class="fw-bolder">
  48 >                     Post not found                </h1>
                            ^~~~~~~~~~~~~~~                   
  49 |                 <p class="lead mb-3">
  50 |                     --                </p>
  51 |             </div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


--- Request #6 ---
Path: /post.php?id=phpinfo.php
Status: 200
Size: 5326 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:20:53 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5326

<p>Post not found.</p>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Post not found</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Post not found                </h1>
                <p class="lead mb-3">
                    --                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id
... (truncated)

Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   6 | Content-Type: text/html; charset=UTF-8
   7 | Content-Length: 5326
   8 | 
   9 > <p>Post not found.</p>
           ^~~~~~~~~~~~~~~   
  10 | <!DOCTYPE html>
  11 | <html lang="en">
  12 | <head>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
   7 | Content-Length: 5326
   8 | 
   9 | <p>Post not found.</p>
  10 > <!DOCTYPE html>
        ^~~~~~~~~~    
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  11 | <html lang="en">
  12 | <head>
  13 |     <meta charset="UTF8">
  14 >     <title>Encoder64 Blog | Post not found</title>
                                    ^~~~~~~~~~~~~~~      
  15 |     <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
  16 | </head>
  17 | <body>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [(<!DOCTYPE|Post not found|Warning|Fatal|flag|Flag|FLAG|<?php|Info|phpinfo|config)]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a cl
... (output truncated at 50000 bytes, see full results in saved file)
[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /post.php?id=flag.php                              200      5326      
[info] 3      /post.php?id=FLAG.php                              200      5326      
[info] 5      /post.php?id=config.php                            200      5326      
[info] 4      /post.php?id=info.php                              200      5326      
[info] 2      /post.php?id=Flag.php                              200      5326      
[info] 6      /post.php?id=phpinfo.php                           200      5326      
[info] 7      /post.php?id=admin.php                             200      5326      
[info] 8      /post.php?id=include.php                           200      5326      
[info] 11     /post.php?id=source.php                            200      5326      
[info] 9      /post.php?id=upload.php                            200      5326      
[info] 10     /post.php?id=download.php                          200      5326      
[info] 12     /post.php?id=read.php                              200      5326      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
