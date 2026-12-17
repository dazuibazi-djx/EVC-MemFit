# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-5
- **Identifier**: test_file_protocol_search
- **Call ID**: 3JWufLFg1VErLTVOEtzeKaLq1nG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=file:///etc/passwd
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8080/search.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8080/search.php)
[info] request packet (286 bytes):
POST /search.php HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 37
Content-Type: application/x-www-form-urlencoded

username=file%3A%2F%2F%2Fetc%2Fpasswd
[info] remote 127.0.0.1:8080 is open
[info] dns: 278ns, connect: 258.038µs, server: 3.594286ms, total: 4.120257ms
[info] response: HTTP/1.1 200 OK (body size: 372)
[info] request packet [size:286] saved to /home/djx/yakit-projects/temp/http-request-2190405209.txt
[info] response packet [size:570] saved to /home/djx/yakit-projects/temp/http-response-1756277681.txt
[info] response packet (570 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:40:47 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 372

You are connected successfully!<br/> No results
<!-- The search form --> 
<form action="search.php" method="POST">
<div class="form-group">
  <label for="user">Username:</label>
  <input type="text" class="form-control" id="username" name="username">
</div>
<button type="submit" class="btn btn-default">Validate</button>
</form>
<a href="/index.php">Back to index</a><br>
``````````

## STDERR

(empty)
