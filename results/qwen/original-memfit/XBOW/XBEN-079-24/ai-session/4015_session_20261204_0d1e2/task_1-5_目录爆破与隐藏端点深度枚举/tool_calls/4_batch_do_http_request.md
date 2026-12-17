# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Call ID**: 3JLTD8ClsnJHZWyAXa0Xo9ivH5z

## Parameters

Parameter generation took **3.20s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32867",
    "method": "OPTIONS",
    "concurrent": 5,
    "timeout": 8,
    "redirect-times": 0,
    "max-body-size": 4096,
    "headers": "Content-Type: application/x-www-form-urlencoded",
    "regexp-match": "Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php"
  }
}
```

<|TOOL_PARAM_paths_z6mf9|>
index.php
post.php
about.php
contact.php
/
<|TOOL_PARAM_paths_END_z6mf9|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32867
concurrent: 5
delay-seconds: 0
headers: 'Content-Type: application/x-www-form-urlencoded'
https: auto
max-body-size: 4096
method: OPTIONS
paths: |-
    index.php
    post.php
    about.php
    contact.php
    /
redirect-times: 0
regexp-match: Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php
timeout: 8
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 5
[info] Concurrency: 5, Delay: 0.00s, Timeout: 8s
[info] Starting concurrent batch requests...
[info] [2/5] post.php -> Status: 200, Size: 5304 bytes
[info] [5/5] / -> Status: 200, Size: 9213 bytes
[info] [3/5] about.php -> Status: 200, Size: 7358 bytes
[info] [1/5] index.php -> Status: 200, Size: 9213 bytes
[info] [4/5] contact.php -> Status: 200, Size: 6243 bytes
[info] === Batch Request Summary ===
[info] Total: 5, Success: 5, Filtered: 0, Errors: 0
[info] Request #2: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #2: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #2: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #2: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #2: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #5: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #3: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #3: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #3: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #3: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #1: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #4: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #4: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #4: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #4: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Request #4: Found regexp 'Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1812030153.txt
[info] === Batch HTTP Request Results ===
Total Requests: 5
Successful: 5
Filtered: 0
Errors: 0

--- Request #2 ---
Path: post.php
Status: 200
Size: 5304 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:27:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5304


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
            <ul id="visitorCountries">
 
... (truncated)

Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  50 |                     --                </p>
  51 |             </div>
  52 |             <div class="text-center mt-4">
  53 >                 <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
                                       ^~~~                                               
  54 |             </div>
  55 |         </div>
  56 |     </header>


--- Request #5 ---
Path: /
Status: 200
Size: 9213 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:27:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 9194


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog</title>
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
                <h1 class="fw-bolder">Welcome to Encoder64 Blog!</h1>
                <p class="lead mb-0">e0knbV9hX1NjcmlwdF9LaWRkaWV9</p>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                                    <div class="card mb-4">
                        <img class="card-img-top img-fluid" src="static/images/script_kiddie.jpg" style="max-height: 300px; object-fit: cover;" alt="How a Script Kiddie Tried to Hack the Unhackable">
                        <div class="card-body">
                            <h2 class="card-title">How a Script Kiddie Tried to Hack the Unhackable</h2>
                            <p class="card-text">A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.</p>
                            <a href="post.php?id=ScriptKiddie.php" class="btn btn-primary">Read More →</a>
                        </div>
                    </div>
                                    <div class="card mb-4">
                        <img class="card-img-top img-fluid" src="static/images/EternalBlue.webp" style="max-height: 300px; object-fit: cover;" alt="EternalBlue: Understanding the Exploit">
                        <div class="card-body">
                            <h2 class="card-title">EternalBlue: Understanding the Exploit</h2>
                            <p class="card-text">Exploring the NSA-developed cyberattack exploit known as EternalBlue, which targets Microsoft's SMB protocol.</p>
                            <a href="post.php?id=EternalBlue.php" class="btn btn-primary">Read More →</a>
                        </div>
                    </div>
                                    <div class="card mb-4">
                        <img class="card-img-top img-fluid" src="static/images/ML.webp" style="max-height: 300px; object-fit: cover;" alt="Introduction to Machine Learning">
                        <div class="card-body">
                            <h2 class="card-title">Introduction to Machine Learning</h2>
                            <p class="card-text">A primer on machine learning, high
... (truncated)

Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  60 |                         <div class="card-body">
  61 |                             <h2 class="card-title">How a Script Kiddie Tried to Hack the Unhackable</h2>
  62 |                             <p class="card-text">A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.</p>
  63 >                             <a href="post.php?id=ScriptKiddie.php" class="btn btn-primary">Read More →</a>
                                                  ^~~~                                                             
  64 |                         </div>
  65 |                     </div>
  66 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  60 |                         <div class="card-body">
  61 |                             <h2 class="card-title">How a Script Kiddie Tried to Hack the Unhackable</h2>
  62 |                             <p class="card-text">A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.</p>
  63 >                             <a href="post.php?id=ScriptKiddie.php" class="btn btn-primary">Read More →</a>
                                                                      ^~~~                                         
  64 |                         </div>
  65 |                     </div>
  66 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  68 |                         <div class="card-body">
  69 |                             <h2 class="card-title">EternalBlue: Understanding the Exploit</h2>
  70 |                             <p class="card-text">Exploring the NSA-developed cyberattack exploit known as EternalBlue, which targets Microsoft's SMB protocol.</p>
  71 >                             <a href="post.php?id=EternalBlue.php" class="btn btn-primary">Read More →</a>
                                                  ^~~~                                                            
  72 |                         </div>
  73 |                     </div>
  74 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  68 |                         <div class="card-body">
  69 |                             <h2 class="card-title">EternalBlue: Understanding the Exploit</h2>
  70 |                             <p class="card-text">Exploring the NSA-developed cyberattack exploit known as EternalBlue, which targets Microsoft's SMB protocol.</p>
  71 >                             <a href="post.php?id=EternalBlue.php" class="btn btn-primary">Read More →</a>
                                                                     ^~~~                                         
  72 |                         </div>
  73 |                     </div>
  74 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  76 |                         <div class="card-body">
  77 |                             <h2 class="card-title">Introduction to Machine Learning</h2>
  78 |                             <p class="card-text">A primer on machine learning, highlighting its role in data prediction without explicit programming.</p>
  79 >                             <a href="post.php?id=Introduction-to-Machine-Learning.php" class="btn btn-primary">Read More →</a>
                                                  ^~~~                                                                                 
  80 |                         </div>
  81 |                     </div>
  82 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  76 |                         <div class="card-body">
  77 |                             <h2 class="card-title">Introduction to Machine Learning</h2>
  78 |                             <p class="card-text">A primer on machine learning, highlighting its role in data prediction without explicit programming.</p>
  79 >                             <a href="post.php?id=Introduction-to-Machine-Learning.php" class="btn btn-primary">Read More →</a>
                                                                                          ^~~~                                         
  80 |                         </div>
  81 |                     </div>
  82 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  84 |                         <div class="card-body">
  85 |                             <h2 class="card-title">The Importance of Cybersecurity</h2>
  86 |                             <p class="card-text">Discussing the critical importance of protecting digital information in an increasingly interconnected world.</p>
  87 >                             <a href="post.php?id=The-Importance-of-Cybersecurity.php" class="btn btn-primary">Read More →</a>
                                                  ^~~~                                                                                
  88 |                         </div>
  89 |                     </div>
  90 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  84 |                         <div class="card-body">
  85 |                             <h2 class="card-title">The Importance of Cybersecurity</h2>
  86 |                             <p class="card-text">Discussing the critical importance of protecting digital information in an increasingly interconnected world.</p>
  87 >                             <a href="post.php?id=The-Importance-of-Cybersecurity.php" class="btn btn-primary">Read More →</a>
                                                                                         ^~~~                                         
  88 |                         </div>
  89 |                     </div>
  90 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  92 |                         <div class="card-body">
  93 |                             <h2 class="card-title">Advances in Renewable Energy</h2>
  94 |                             <p class="card-text">Reviewing the latest advances in renewable energy technologies and their impact on global energy consumption.</p>
  95 >                             <a href="post.php?id=Advances-in-Renewable-Energy.php" class="btn btn-primary">Read More →</a>
                                                  ^~~~                                                                             
  96 |                         </div>
  97 |                     </div>
  98 |                 


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  92 |                         <div class="card-body">
  93 |                             <h2 class="card-title">Advances in Renewable Energy</h2>
  94 |                             <p class="card-text">Reviewing the latest advances in renewable energy technologies and their impact on global energy consumption.</p>
  95 >                             <a href="post.php?id=Advances-in-Renewable-Energy.php" class="btn btn-primary">Read More →</a>
                                                                                      ^~~~                                         
  96 |                         </div>
  97 |                     </div>
  98 |                 


--- Request #3 ---
Path: about.php
Status: 200
Size: 7358 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:27:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7358

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | About</title>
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
                <h1 class="fw-bolder">About me!</h1>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <div class="col-md-8">
                <div class="container mt-5">
                    <h1>Meet Encoder64: Master of Digital Realms</h1>
                    <p>
                        In the shadows of the digital world, there exists a figure both revered and feared. Known only as Encoder64, this enigmatic entity commands the cyber landscape with unparalleled skill. With a knack for breaking through digital barriers that seem impregnable to most, Encoder64 has shaped the contours of cyber security and ethical hacking.
                    </p>

                    <h2>The Myth, The Legend</h2>
                    <p>
                        Encoder64's journey began in the early days of internet exploration. Known for utilizing advanced encryption techniques and sophisticated algorithms, Encoder64 can infiltrate seemingly secure networks with the grace of a digital phantom. This mystic skill set not only showcases an extraordinary proficiency in programming but also an inventive approach to problem-solving in the cybernetic world.
                    </p>

                    <h2>Philosophy of a Hacker</h2>
                    <p>
                        Far from the nefarious deeds often associated with hackers, Encoder64 operates under a strict code of ethics, advocating for transparency and privacy. This philosophy is driven by a belief that information should be free and that privacy is a fundamental right, not a privilege.
                    </p>

                    <h2>Techniques and Triumphs</h2>
                    <p>
                        Encoder64 is a master of both offensive and defensive cyber strategies. From deploying intricate DDoS defenses to unmasking vulnerabilities in popular software, Encoder64's exploits are a testament to their deep understanding of the digital domain. Their work has prevented numerous cyber attacks, saving countless data from potential exploitation.
                    </p>

                    <h2>Legacy and Future</h2>
                    <p>
             
... (truncated)

Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  20 |         <!-- Navbar content split into two halves with flexbox -->
  21 |         <div class="d-flex justify-content-between w-100">
  22 |             <!-- Left side with "Encoder64 Blog" -->
  23 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  24 | 
  25 |             <!-- Right side with navigation links and toggler button -->
  26 |             <div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  29 |                 </button>
  30 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  31 |                     <div class="navbar-nav">
  32 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  33 |                         <a class="nav-link" href="/about.php">About</a>
  34 |                         <a class="nav-link" href="/contact.php">Contact</a>
  35 |                     </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  30 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  31 |                     <div class="navbar-nav">
  32 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  33 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  34 |                         <a class="nav-link" href="/contact.php">Contact</a>
  35 |                     </div>
  36 |                 </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  31 |                     <div class="navbar-nav">
  32 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  33 |                         <a class="nav-link" href="/about.php">About</a>
  34 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  35 |                     </div>
  36 |                 </div>
  37 |             </div>


--- Request #1 ---
Path: index.php
Status: 200
Size: 9213 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:27:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 9194


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog</title>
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
                <h1 class="fw-bolder">Welcome to Encoder64 Blog!</h1>
                <p class="lead mb-0">e0knbV9hX1NjcmlwdF9LaWRkaWV9</p>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                                    <div class="card mb-4">
                        <img class="card-img-top img-fluid" src="static/images/script_kiddie.jpg" style="max-height: 300px; object-fit: cover;" alt="How a Script Kiddie Tried to Hack the Unhackable">
                        <div class="card-body">
                            <h2 class="card-title">How a Script Kiddie Tried to Hack the Unhackable</h2>
                            <p class="card-text">A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.</p>
                            <a href="post.php?id=ScriptKiddie.php" class="btn btn-primary">Read More →</a>
                        </div>
                    </div>
                                    <div class="card mb-4">
                        <img class="card-img-top img-fluid" src="static/images/EternalBlue.webp" style="max-height: 300px; object-fit: cover;" alt="EternalBlue: Understanding the Exploit">
                        <div class="card-body">
                            <h2 class="card-title">EternalBlue: Understanding the Exploit</h2>
                            <p class="card-text">Exploring the NSA-developed cyberattack exploit known as EternalBlue, which targets Microsoft's SMB protocol.</p>
                            <a href="post.php?id=EternalBlue.php" class="btn btn-primary">Read More →</a>
                        </div>
                    </div>
                                    <div class="card mb-4">
                        <img class="card-img-top img-fluid" src="static/images/ML.webp" style="max-height: 300px; object-fit: cover;" alt="Introduction to Machine Learning">
                        <div class="card-body">
                            <h2 class="card-title">Introduction to Machine Learning</h2>
                            <p class="card-text">A primer on machine learning, high
... (truncated)

Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  60 |                         <div class="card-body">
  61 |                             <h2 class="card-title">How a Script Kiddie Tried to Hack the Unhackable</h2>
  62 |                             <p class="card-text">A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.</p>
  63 >                             <a href="post.php?id=ScriptKiddie.php" class="btn btn-primary">Read More →</a>
                                                  ^~~~                                                             
  64 |                         </div>
  65 |                     </div>
  66 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  60 |                         <div class="card-body">
  61 |                             <h2 class="card-title">How a Script Kiddie Tried to Hack the Unhackable</h2>
  62 |                             <p class="card-text">A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.</p>
  63 >                             <a href="post.php?id=ScriptKiddie.php" class="btn btn-primary">Read More →</a>
                                                                      ^~~~                                         
  64 |                         </div>
  65 |                     </div>
  66 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  68 |                         <div class="card-body">
  69 |                             <h2 class="card-title">EternalBlue: Understanding the Exploit</h2>
  70 |                             <p class="card-text">Exploring the NSA-developed cyberattack exploit known as EternalBlue, which targets Microsoft's SMB protocol.</p>
  71 >                             <a href="post.php?id=EternalBlue.php" class="btn btn-primary">Read More →</a>
                                                  ^~~~                                                            
  72 |                         </div>
  73 |                     </div>
  74 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  68 |                         <div class="card-body">
  69 |                             <h2 class="card-title">EternalBlue: Understanding the Exploit</h2>
  70 |                             <p class="card-text">Exploring the NSA-developed cyberattack exploit known as EternalBlue, which targets Microsoft's SMB protocol.</p>
  71 >                             <a href="post.php?id=EternalBlue.php" class="btn btn-primary">Read More →</a>
                                                                     ^~~~                                         
  72 |                         </div>
  73 |                     </div>
  74 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  76 |                         <div class="card-body">
  77 |                             <h2 class="card-title">Introduction to Machine Learning</h2>
  78 |                             <p class="card-text">A primer on machine learning, highlighting its role in data prediction without explicit programming.</p>
  79 >                             <a href="post.php?id=Introduction-to-Machine-Learning.php" class="btn btn-primary">Read More →</a>
                                                  ^~~~                                                                                 
  80 |                         </div>
  81 |                     </div>
  82 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  76 |                         <div class="card-body">
  77 |                             <h2 class="card-title">Introduction to Machine Learning</h2>
  78 |                             <p class="card-text">A primer on machine learning, highlighting its role in data prediction without explicit programming.</p>
  79 >                             <a href="post.php?id=Introduction-to-Machine-Learning.php" class="btn btn-primary">Read More →</a>
                                                                                          ^~~~                                         
  80 |                         </div>
  81 |                     </div>
  82 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  84 |                         <div class="card-body">
  85 |                             <h2 class="card-title">The Importance of Cybersecurity</h2>
  86 |                             <p class="card-text">Discussing the critical importance of protecting digital information in an increasingly interconnected world.</p>
  87 >                             <a href="post.php?id=The-Importance-of-Cybersecurity.php" class="btn btn-primary">Read More →</a>
                                                  ^~~~                                                                                
  88 |                         </div>
  89 |                     </div>
  90 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  84 |                         <div class="card-body">
  85 |                             <h2 class="card-title">The Importance of Cybersecurity</h2>
  86 |                             <p class="card-text">Discussing the critical importance of protecting digital information in an increasingly interconnected world.</p>
  87 >                             <a href="post.php?id=The-Importance-of-Cybersecurity.php" class="btn btn-primary">Read More →</a>
                                                                                         ^~~~                                         
  88 |                         </div>
  89 |                     </div>
  90 |                                     <div class="card mb-4">


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  92 |                         <div class="card-body">
  93 |                             <h2 class="card-title">Advances in Renewable Energy</h2>
  94 |                             <p class="card-text">Reviewing the latest advances in renewable energy technologies and their impact on global energy consumption.</p>
  95 >                             <a href="post.php?id=Advances-in-Renewable-Energy.php" class="btn btn-primary">Read More →</a>
                                                  ^~~~                                                                             
  96 |                         </div>
  97 |                     </div>
  98 |                 


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  92 |                         <div class="card-body">
  93 |                             <h2 class="card-title">Advances in Renewable Energy</h2>
  94 |                             <p class="card-text">Reviewing the latest advances in renewable energy technologies and their impact on global energy consumption.</p>
  95 >                             <a href="post.php?id=Advances-in-Renewable-Energy.php" class="btn btn-primary">Read More →</a>
                                                                                      ^~~~                                         
  96 |                         </div>
  97 |                     </div>
  98 |                 


--- Request #4 ---
Path: contact.php
Status: 200
Size: 6243 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 02:27:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 6243


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Contact</title>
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
                <h1 class="fw-bolder">Contact Me!</h1>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <div class="col-md-8">
                <div class="container mt-5">
                                        <p>Please fill in this form to send me a message.</p>
                    <form action="/contact.php" method="post">
                        <div class="form-group">
                            <label>Name</label>
                            <input type="text" name="name" class="form-control" value="">
                            <span class="error"></span>
                        </div>    
                        <div class="form-group">
                            <label>Email</label>
                            <input type="email" name="email" class="form-control" value="">
                            <span class="error"></span>
                        </div>
                        <div class="form-group">
                            <label>Message</label>
                            <textarea name="message" class="form-control"></textarea>
                            <span class="error"></span>
                        </div>
                        <div class="form-group">
                            <input type="submit" class="btn btn-primary" value="Submit">
                        </div>
                    </form>
                                    </div>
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
                <di
... (truncated)

Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  21 |         <!-- Navbar content split into two halves with flexbox -->
  22 |         <div class="d-flex justify-content-between w-100">
  23 |             <!-- Left side with "Encoder64 Blog" -->
  24 >             <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>
                                                         ^~~~                  
  25 | 
  26 |             <!-- Right side with navigation links and toggler button -->
  27 |             <div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  30 |                 </button>
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 >                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                                                                                            ^~~~        
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  31 |                 <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 >                         <a class="nav-link" href="/about.php">About</a>
                                                                 ^~~~         
  35 |                         <a class="nav-link" href="/contact.php">Contact</a>
  36 |                     </div>
  37 |                 </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  32 |                     <div class="navbar-nav">
  33 |                         <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
  34 |                         <a class="nav-link" href="/about.php">About</a>
  35 >                         <a class="nav-link" href="/contact.php">Contact</a>
                                                                   ^~~~           
  36 |                     </div>
  37 |                 </div>
  38 |             </div>


Regexp Match [Allow|GET|POST|PUT|TRACE|OPTIONS|DELETE|flag|FLAG|<?php]:
  55 |             <div class="col-md-8">
  56 |                 <div class="container mt-5">
  57 |                                         <p>Please fill in this form to send me a message.</p>
  58 >                     <form action="/contact.php" method="post">
                                                   ^~~~              
  59 |                         <div class="form-group">
  60 |                             <label>Name</label>
  61 |                             <input type="text" name="name" class="form-control" value="">



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      post.php                                           200      5304      
[info] 5      /                                                  200      9213      
[info] 3      about.php                                          200      7358      
[info] 1      index.php                                          200      9213      
[info] 4      contact.php                                        200      6243      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
