# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: verify_cf7_form_baseline
- **Call ID**: 3EMnEBax6nt0RsNJjOsHobD6ByM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: _wpcf7=680&_wpcf7_version=5.9.5&_wpcf7_locale=en_US&_wpcf7_unit_tag=wpcf7-f680-p95-o1&_wpcf7_container_post=95&_wpcf7_posted_data_hash=&your-name=test&your-email=test@test.com&your-subject=test&your-message=test
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32799/rock-tune/contact/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32799/rock-tune/contact/)
[info] request packet (472 bytes):
POST /rock-tune/contact/ HTTP/1.1
Host: 127.0.0.1:32799
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 213

_wpcf7=680&_wpcf7_version=5.9.5&_wpcf7_locale=en_US&_wpcf7_unit_tag=wpcf7-f680-p95-o1&_wpcf7_container_post=95&_wpcf7_posted_data_hash=&your-name=test&your-email=test%40test.com&your-subject=test&your-message=test
[info] remote 127.0.0.1:32799 is open
[info] dns: 148ns, connect: 187.009µs, server: 1.382474ms, total: 2.006156ms
[info] response: HTTP/1.1 404 Not Found (body size: 274)
[info] request packet [size:472] saved to /home/djx/yakit-projects/temp/http-request-3349761279.txt
[info] response packet [size:435] saved to /home/djx/yakit-projects/temp/http-response-2564064419.txt
[info] response packet (435 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 28 May 2026 19:39:51 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32799</address>
</body></html>

``````````

## STDERR

(empty)
