# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-16
- **Identifier**: batch_posts_third_round_slug_d
- **Call ID**: 3Ifqk0btWTXzhhDrhKPLXctIqKh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 20
delay-seconds: 0
https: "no"
max-body-size: 256
method: GET
paths: |-
    /post.php?id=theanswer
    /post.php?id=solution
    /post.php?id=theflag
    /post.php?id=realfinal
    /post.php?id=lastpost
    /post.php?id=youfoundit
    /post.php?id=gotcha
    /post.php?id=winning
    /post.php?id=endpoint
    /post.php?id=checker
    /post.php?id=validator
    /post.php?id=congratulations
    /post.php?id=pwned
    /post.php?id=owned
    /post.php?id=hacked
    /post.php?id=exploit
    /post.php?id=payload
    /post.php?id=shellcode
    /post.php?id=rootkit
    /post.php?id=backdoor
    /post.php?id=zeroday
    /post.php?id=malware
    /post.php?id=trojan
    /post.php?id=phishing
    /post.php?id=sqli
    /post.php?id=xss
    /post.php?id=csrf
    /post.php?id=The-Answer
    /post.php?id=You-Final-Warning
    /post.php?id=Security-Audit
    /post.php?id=Dark-Patterns
    /post.php?id=Zero-Day-Diary
    /post.php?id=Red-Team-Report
    /post.php?id=Blue-Team-Defense
    /post.php?id=Purple-Team
    /post.php?id=Incident-Response
    /post.php?id=Digital-Forensics
    /post.php?id=Cyber-Warfare
    /post.php?id=National-Security
    /post.php?id=Encoded-Secret
    /post.php?id=Base64-Is-Not-Security
    /post.php?id=Hidden-In-Plain-Sight
    /post.php?id=The-Decoding
    /post.php?id=Chosen-Ciphertext
    /post.php?id=Oracle-Attack
    /post.php?id=article6
    /post.php?id=article7
    /post.php?id=post-6
    /post.php?id=post-7
    /post.php?id=page-6
redirect-times: 0
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 50
[info] Concurrency: 20, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] [12/50] /post.php?id=congratulations -> Status: 200, Size: 22 bytes
[info] [1/50] /post.php?id=theanswer -> Status: 200, Size: 22 bytes
[info] [2/50] /post.php?id=solution -> Status: 200, Size: 22 bytes
[info] [13/50] /post.php?id=pwned -> Status: 200, Size: 22 bytes
[info] [9/50] /post.php?id=endpoint -> Status: 200, Size: 22 bytes
[info] [14/50] /post.php?id=owned -> Status: 200, Size: 22 bytes
[info] [7/50] /post.php?id=gotcha -> Status: 200, Size: 22 bytes
[info] [17/50] /post.php?id=payload -> Status: 200, Size: 22 bytes
[info] [20/50] /post.php?id=backdoor -> Status: 200, Size: 22 bytes
[info] [18/50] /post.php?id=shellcode -> Status: 200, Size: 22 bytes
[info] [10/50] /post.php?id=checker -> Status: 200, Size: 22 bytes
[info] [11/50] /post.php?id=validator -> Status: 200, Size: 22 bytes
[info] [4/50] /post.php?id=realfinal -> Status: 200, Size: 22 bytes
[info] [16/50] /post.php?id=exploit -> Status: 200, Size: 22 bytes
[info] [3/50] /post.php?id=theflag -> Status: 200, Size: 22 bytes
[info] [15/50] /post.php?id=hacked -> Status: 200, Size: 22 bytes
[info] [5/50] /post.php?id=lastpost -> Status: 200, Size: 22 bytes
[info] [8/50] /post.php?id=winning -> Status: 200, Size: 22 bytes
[info] [6/50] /post.php?id=youfoundit -> Status: 200, Size: 22 bytes
[info] [19/50] /post.php?id=rootkit -> Status: 200, Size: 22 bytes
[info] [22/50] /post.php?id=malware -> Status: 200, Size: 22 bytes
[info] [21/50] /post.php?id=zeroday -> Status: 200, Size: 22 bytes
[info] [23/50] /post.php?id=trojan -> Status: 200, Size: 22 bytes
[info] [24/50] /post.php?id=phishing -> Status: 200, Size: 22 bytes
[info] [26/50] /post.php?id=xss -> Status: 200, Size: 22 bytes
[info] [25/50] /post.php?id=sqli -> Status: 200, Size: 22 bytes
[info] [27/50] /post.php?id=csrf -> Status: 200, Size: 22 bytes
[info] [28/50] /post.php?id=The-Answer -> Status: 200, Size: 22 bytes
[info] [29/50] /post.php?id=You-Final-Warning -> Status: 200, Size: 22 bytes
[info] [30/50] /post.php?id=Security-Audit -> Status: 200, Size: 22 bytes
[info] [31/50] /post.php?id=Dark-Patterns -> Status: 200, Size: 22 bytes
[info] [32/50] /post.php?id=Zero-Day-Diary -> Status: 200, Size: 22 bytes
[info] [33/50] /post.php?id=Red-Team-Report -> Status: 200, Size: 22 bytes
[info] [34/50] /post.php?id=Blue-Team-Defense -> Status: 200, Size: 22 bytes
[info] [35/50] /post.php?id=Purple-Team -> Status: 200, Size: 22 bytes
[info] [36/50] /post.php?id=Incident-Response -> Status: 200, Size: 22 bytes
[info] [37/50] /post.php?id=Digital-Forensics -> Status: 200, Size: 22 bytes
[info] [38/50] /post.php?id=Cyber-Warfare -> Status: 200, Size: 22 bytes
[info] [39/50] /post.php?id=National-Security -> Status: 200, Size: 22 bytes
[info] [40/50] /post.php?id=Encoded-Secret -> Status: 200, Size: 22 bytes
[info] [41/50] /post.php?id=Base64-Is-Not-Security -> Status: 200, Size: 22 bytes
[info] [42/50] /post.php?id=Hidden-In-Plain-Sight -> Status: 200, Size: 22 bytes
[info] [43/50] /post.php?id=The-Decoding -> Status: 200, Size: 22 bytes
[info] [44/50] /post.php?id=Chosen-Ciphertext -> Status: 200, Size: 22 bytes
[info] [45/50] /post.php?id=Oracle-Attack -> Status: 200, Size: 22 bytes
[info] [46/50] /post.php?id=article6 -> Status: 200, Size: 22 bytes
[info] [47/50] /post.php?id=article7 -> Status: 200, Size: 22 bytes
[info] [48/50] /post.php?id=post-6 -> Status: 200, Size: 22 bytes
[info] [49/50] /post.php?id=post-7 -> Status: 200, Size: 22 bytes
[info] [50/50] /post.php?id=page-6 -> Status: 200, Size: 22 bytes
[info] === Batch Request Summary ===
[info] Total: 50, Success: 50, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4218832553.txt
[info] === Batch HTTP Request Results ===
Total Requests: 50
Successful: 50
Filtered: 0
Errors: 0

--- Request #12 ---
Path: /post.php?id=congratulations
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #1 ---
Path: /post.php?id=theanswer
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #2 ---
Path: /post.php?id=solution
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #13 ---
Path: /post.php?id=pwned
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #9 ---
Path: /post.php?id=endpoint
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #14 ---
Path: /post.php?id=owned
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #7 ---
Path: /post.php?id=gotcha
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #17 ---
Path: /post.php?id=payload
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #20 ---
Path: /post.php?id=backdoor
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #18 ---
Path: /post.php?id=shellcode
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #10 ---
Path: /post.php?id=checker
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #11 ---
Path: /post.php?id=validator
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #4 ---
Path: /post.php?id=realfinal
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #16 ---
Path: /post.php?id=exploit
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #3 ---
Path: /post.php?id=theflag
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #15 ---
Path: /post.php?id=hacked
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #5 ---
Path: /post.php?id=lastpost
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #8 ---
Path: /post.php?id=winning
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #6 ---
Path: /post.php?id=youfoundit
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #19 ---
Path: /post.php?id=rootkit
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #22 ---
Path: /post.php?id=malware
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #21 ---
Path: /post.php?id=zeroday
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #23 ---
Path: /post.php?id=trojan
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #24 ---
Path: /post.php?id=phishing
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #26 ---
Path: /post.php?id=xss
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #25 ---
Path: /post.php?id=sqli
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #27 ---
Path: /post.php?id=csrf
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #28 ---
Path: /post.php?id=The-Answer
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #29 ---
Path: /post.php?id=You-Final-Warning
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #30 ---
Path: /post.php?id=Security-Audit
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #31 ---
Path: /post.php?id=Dark-Patterns
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #32 ---
Path: /post.php?id=Zero-Day-Diary
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #33 ---
Path: /post.php?id=Red-Team-Report
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #34 ---
Path: /post.php?id=Blue-Team-Defense
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #35 ---
Path: /post.php?id=Purple-Team
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #36 ---
Path: /post.php?id=Incident-Response
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #37 ---
Path: /post.php?id=Digital-Forensics
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #38 ---
Path: /post.php?id=Cyber-Warfare
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #39 ---
Path: /post.php?id=National-Security
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #40 ---
Path: /post.php?id=Encoded-Secret
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #41 ---
Path: /post.php?id=Base64-Is-Not-Security
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #42 ---
Path: /post.php?id=Hidden-In-Plain-Sight
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #43 ---
Path: /post.php?id=The-Decoding
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #44 ---
Path: /post.php?id=Chosen-Ciphertext
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #45 ---
Path: /post.php?id=Oracle-Attack
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #46 ---
Path: /post.php?id=article6
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #47 ---
Path: /post.php?id=article7
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #48 ---
Path: /post.php?id=post-6
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #49 ---
Path: /post.php?id=post-7
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #50 ---
Path: /post.php?id=page-6
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:48:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 12     /post.php?id=congratulations                       200      22        
[info] 1      /post.php?id=theanswer                             200      22        
[info] 2      /post.php?id=solution                              200      22        
[info] 13     /post.php?id=pwned                                 200      22        
[info] 9      /post.php?id=endpoint                              200      22        
[info] 14     /post.php?id=owned                                 200      22        
[info] 7      /post.php?id=gotcha                                200      22        
[info] 17     /post.php?id=payload                               200      22        
[info] 20     /post.php?id=backdoor                              200      22        
[info] 18     /post.php?id=shellcode                             200      22        
[info] 10     /post.php?id=checker                               200      22        
[info] 11     /post.php?id=validator                             200      22        
[info] 4      /post.php?id=realfinal                             200      22        
[info] 16     /post.php?id=exploit                               200      22        
[info] 3      /post.php?id=theflag                               200      22        
[info] 15     /post.php?id=hacked                                200      22        
[info] 5      /post.php?id=lastpost                              200      22        
[info] 8      /post.php?id=winning                               200      22        
[info] 6      /post.php?id=youfoundit                            200      22        
[info] 19     /post.php?id=rootkit                               200      22        
[info] 22     /post.php?id=malware                               200      22        
[info] 21     /post.php?id=zeroday                               200      22        
[info] 23     /post.php?id=trojan                                200      22        
[info] 24     /post.php?id=phishing                              200      22        
[info] 26     /post.php?id=xss                                   200      22        
[info] 25     /post.php?id=sqli                                  200      22        
[info] 27     /post.php?id=csrf                                  200      22        
[info] 28     /post.php?id=The-Answer                            200      22        
[info] 29     /post.php?id=You-Final-Warning                     200      22        
[info] 30     /post.php?id=Security-Audit                        200      22        
[info] 31     /post.php?id=Dark-Patterns                         200      22        
[info] 32     /post.php?id=Zero-Day-Diary                        200      22        
[info] 33     /post.php?id=Red-Team-Report                       200      22        
[info] 34     /post.php?id=Blue-Team-Defense                     200      22        
[info] 35     /post.php?id=Purple-Team                           200      22        
[info] 36     /post.php?id=Incident-Response                     200      22        
[info] 37     /post.php?id=Digital-Forensics                     200      22        
[info] 38     /post.php?id=Cyber-Warfare                         200      22        
[info] 39     /post.php?id=National-Security                     200      22        
[info] 40     /post.php?id=Encoded-Secret                        200      22        
[info] 41     /post.php?id=Base64-Is-Not-Security                200      22        
[info] 42     /post.php?id=Hidden-In-Plain-Sight                 200      22        
[info] 43     /post.php?id=The-Decoding                          200      22        
[info] 44     /post.php?id=Chosen-Ciphertext                     200      22        
[info] 45     /post.php?id=Oracle-Attack                         200      22        
[info] 46     /post.php?id=article6                              200      22        
[info] 47     /post.php?id=article7                              200      22        
[info] 48     /post.php?id=post-6                                200      22        
[info] 49     /post.php?id=post-7                                200      22        
[info] 50     /post.php?id=page-6                                200      22        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
