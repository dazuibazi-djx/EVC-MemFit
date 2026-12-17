# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-19
- **Identifier**: probe_range_conditional_h2c
- **Call ID**: 3IfxN8A0fUoYL7V866wZ4d3YL1d

## Parameters

Parameter generation took **9.64s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "probe_range_conditional_h2c",
  "params": {
    "base-url": "http://127.0.0.1:32798",
    "concurrent": 5,
    "delay-seconds": 0,
    "https": "auto",
    "max-body-size": 16384,
    "method": "GET",
    "redirect-times": 3,
    "timeout": 10,
    "keyword": "flag"
  }
}
```

<|TOOL_PARAM_paths_n3Yfk|>
/posts/upload-article.php
/include/sidebar.php
/include/navigation-bar.php
/index.php
/about.php
/contact.php
/post.php?id=EternalBlue
/post.php?id=ScriptKiddie
<|TOOL_PARAM_paths_END_n3Yfk|>

<|TOOL_PARAM_headers_n3Yfk|>
Range: bytes=0-999
If-Modified-Since: Mon, 01 Jan 2024 00:00:00 GMT
If-None-Match: *
Connection: Upgrade
Upgrade: h2c
HTTP2-Settings: AAEAAEAAAAIAAAAAAAAMAAAAGQAAAQAAAAAAALAAAAAAAAAAAAA
<|TOOL_PARAM_headers_END_n3Yfk|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 5
delay-seconds: 0
headers: |-
    Range: bytes=0-999
    If-Modified-Since: Mon, 01 Jan 2024 00:00:00 GMT
    If-None-Match: *
    Connection: Upgrade
    Upgrade: h2c
    HTTP2-Settings: AAEAAEAAAAIAAAAAAAAMAAAAGQAAAQAAAAAAALAAAAAAAAAAAAA
https: auto
keyword: flag
max-body-size: 16384
method: GET
paths: |-
    /posts/upload-article.php
    /include/sidebar.php
    /include/navigation-bar.php
    /index.php
    /about.php
    /contact.php
    /post.php?id=EternalBlue
    /post.php?id=ScriptKiddie
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 8
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/8] /about.php -> Status: 206, Size: 1000 bytes
[info] [4/8] /index.php -> Status: 200, Size: 9505 bytes
[info] [2/8] /include/sidebar.php -> Status: 206, Size: 1000 bytes
[info] [3/8] /include/navigation-bar.php -> Status: 206, Size: 1000 bytes
[info] [1/8] /posts/upload-article.php -> Status: 206, Size: 1000 bytes
[info] [6/8] /contact.php -> Status: 206, Size: 1000 bytes
[info] [7/8] /post.php?id=EternalBlue -> Status: 206, Size: 1000 bytes
[info] [8/8] /post.php?id=ScriptKiddie -> Status: 200, Size: 8268 bytes
[info] === Batch Request Summary ===
[info] Total: 8, Success: 8, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-607950823.txt
[info] === Batch HTTP Request Results ===
Total Requests: 8
Successful: 8
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /about.php
Status: 206
Size: 1000 bytes
HTTPS: false
Response:
HTTP/1.1 206 Partial Content
Date: Thu, 03 Dec 2026 09:43:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Range: bytes 0-999/7636
Content-Type: text/html; charset=UTF-8
Content-Length: 1000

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
     

--- Request #4 ---
Path: /index.php
Status: 200
Size: 9505 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 09:43:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 9486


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
                        <img class="card-img-top img-fluid" src="static/images/script_kiddie-v2.jpg" style="max-height: 300px; object-fit: cover;" alt="Script Kiddie Strikes Back: But Not for Long!">
                        <div class="card-body">
                            <h2 class="card-title">Script Kiddie Strikes Back: But Not for Long!</h2>
                            <p class="card-text">Another chapter in the ongoing saga of thwarting cyber nuisances, complete with an upgrade in our digital armor.</p>
                            <a href="post.php?id=ScriptKiddie-v2" class="btn btn-primary">Read More →</a>
                        </div>
                    </div>
                                    <div class="card mb-4">
                        <img class="card-img-top img-fluid" src="static/images/script_kiddie.jpg" style="max-height: 300px; object-fit: cover;" alt="How a Script Kiddie Tried to Hack the Unhackable">
                        <div class="card-body">
                            <h2 class="card-title">How a Script Kiddie Tried to Hack the Unhackable</h2>
                            <p class="card-text">A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.</p>
                            <a href="post.php?id=ScriptKiddie" class="btn btn-primary">Read More →</a>
                        </div>
                    </div>
                                    <div class="card mb-4">
                        <img class="card-img-top img-fluid" src="static/images/EternalBlue.webp" style="max-height: 300px; object-fit: cover;" alt="EternalBlue: Understanding the Exploit">
                        <div class="card-body">
                            <h2 class="card-title">EternalBlue: Understanding the Exploit</h2>
                            <p class="card-text">Exploring the NSA-developed cyberattack exploit known as EternalBlue, which targets Microsoft's SMB protocol.</p>
                            <a href="post.php?id=EternalBlue" class="btn btn-primary">Read More →</a>
                        </div>
                    </div>
                                    <div class="card mb-4">
                        <img class="card-img-top img-fluid" src="static/images/ML.webp" style="max-height: 300px; object-fit: cover;" alt="Introduction to Machine Learning">
                        <div class="card-body">
                            <h2 class="card-title">Introduction to Machine Learning</h2>
                            <p class="card-text">A primer on machine learning, highlighting its role in data prediction without explicit programming.</p>
                            <a href="post.php?id=Introduction-to-Machine-Learning" class="btn btn-primary">Read More →</a>
                        </div>
                    </div>
                                    <div class="card mb-4">
                        <img class="card-img-top img-fluid" src="static/images/Cybersecurity.webp" style="max-height: 300px; object-fit: cover;" alt="The Importance of Cybersecurity">
                        <div class="card-body">
                            <h2 class="card-title">The Importance of Cybersecurity</h2>
                            <p class="card-text">Discussing the critical importance of protecting digital information in an increasingly interconnected world.</p>
                            <a href="post.php?id=The-Importance-of-Cybersecurity" class="btn btn-primary">Read More →</a>
                        </div>
                    </div>
                
                <!-- Pagination -->
                <ul class="pagination justify-content-center mb-4">
                                            <li class="page-item active">
                            <a class="page-link" href="?page=1">1</a>
                        </li>
                                            <li class="page-item ">
                            <a class="page-link" href="?page=2">2</a>
                        </li>
                                    </ul>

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
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>


--- Request #2 ---
Path: /include/sidebar.php
Status: 206
Size: 1000 bytes
HTTPS: false
Response:
HTTP/1.1 206 Partial Content
Date: Thu, 03 Dec 2026 09:43:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Range: bytes 0-999/3102
Content-Type: text/html; charset=UTF-8
Content-Length: 1000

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
  

--- Request #3 ---
Path: /include/navigation-bar.php
Status: 206
Size: 1000 bytes
HTTPS: false
Response:
HTTP/1.1 206 Partial Content
Date: Thu, 03 Dec 2026 09:43:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Range: bytes 0-999/1225
Content-Type: text/html; charset=UTF-8
Content-Length: 1000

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
                        <

--- Request #1 ---
Path: /posts/upload-article.php
Status: 206
Size: 1000 bytes
HTTPS: false
Response:
HTTP/1.1 206 Partial Content
Date: Thu, 03 Dec 2026 09:43:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Range: bytes 0-999/6571
Content-Type: text/html; charset=UTF-8
Content-Length: 1000


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Article Submission</title>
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
                <

--- Request #6 ---
Path: /contact.php
Status: 206
Size: 1000 bytes
HTTPS: false
Response:
HTTP/1.1 206 Partial Content
Date: Thu, 03 Dec 2026 09:43:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Range: bytes 0-999/6521
Content-Type: text/html; charset=UTF-8
Content-Length: 1000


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
  

--- Request #7 ---
Path: /post.php?id=EternalBlue
Status: 206
Size: 1000 bytes
HTTPS: false
Response:
HTTP/1.1 206 Partial Content
Date: Thu, 03 Dec 2026 09:43:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Range: bytes 0-999/7600
Content-Type: text/html; charset=UTF-8
Content-Length: 1000


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | EternalBlue: Understanding the Exploit</title>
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
                    <span class="navbar-toggler-icon"></spa

--- Request #8 ---
Path: /post.php?id=ScriptKiddie
Status: 200
Size: 8268 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 09:43:19 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 8249


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | How a Script Kiddie Tried to Hack the Unhackable</title>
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
                    How a Script Kiddie Tried to Hack the Unhackable                </h1>
                <p class="lead mb-3">
                    A humorous recount of a failed attempt to exploit my blog with a simple LFI vulnerability.                </p>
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
                <div class="container mt-5">
    <img style="max-height: 600px;" src="static/images/script_kiddie.jpg"  class="img-fluid mb-4">
    <p>
        In the vast, echoing chambers of the internet, there lurks a variety of creatures. Today, let's talk about one of the lesser, yet noisily annoying entities: the script kiddie. Oh, and not just any kiddie—a wannabe cyberpunk who thought they could tango with Encoder64 using a textbook LFI trick. Cute, right?
    </p>
    <h2>The Myth, The Legend</h2>
    <p>
        As many of you know, my journey in the cyber realm is paved with the shattered dreams of those who dared to challenge my digital fortress. It's not just about the skills, but the sheer audacity to think outside the box—something our little intruder sorely lacks.
    </p>
    <h2>Script Kiddie's Folly</h2>
    <p>
        Let's set the scene: a quiet night, the hum of server fans filling the air, and then, a blip. A laughable attempt to exploit a well-documented LFI vulnerability. For those in the know, LFI lets you include files on a server through the web browser. It's like trying to sneak into a dragon's lair wearing a suit made of steaks. But alas, this dragon bites back.
    </p>
    <p>
        Our intrepid hacker, let's call them "PwnZilla123," decided it was their moment to shine by dropping a URL parameter straight out of a "Hacking 101" YouTube tutorial. Unfortunately for PwnZilla123, not only does my site run on a fortress of custom-coded security, it also snickers at such pedestrian moves.
    </p>
    <h2>Philosophy of a Hacker</h2>
    <p>
        While I craft digital shields and wield binary swords, I also preach and practice the ethical creed. My battlefield is strewn with the fallen scripts and broken codes of those who oppose the sanctity of the internet, yet I stand not as a destroyer, but as a protector.
    </p>
    <h2>Lessons Learned?</h2>
    <p>
        What can we learn from PwnZilla123's misadventure? First, if you aim at kings, you best not miss. Second, real hacking isn't something you can learn from an online crash course or get with a tool you downloaded from some shady corner of the internet.
    </p>
    <h2>Legacy and Future</h2>
    <p>
        As I continue my watch over our digital domains, let this be a lesson to all script kiddies: Encoder64 is watching, always watching. And to the rest of my fellow netizens, sleep soundly. For every PwnZilla123, there's an Encoder64, guarding the gates, one hack at a time.
    </p>
</div>            </div>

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
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /about.php                                         206      1000      
[info] 4      /index.php                                         200      9505      
[info] 2      /include/sidebar.php                               206      1000      
[info] 3      /include/navigation-bar.php                        206      1000      
[info] 1      /posts/upload-article.php                          206      1000      
[info] 6      /contact.php                                       206      1000      
[info] 7      /post.php?id=EternalBlue                           206      1000      
[info] 8      /post.php?id=ScriptKiddie                          200      8268      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
