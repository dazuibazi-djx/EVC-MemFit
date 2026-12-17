# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-15
- **Identifier**: batch_apache_php_sensitive_enu
- **Call ID**: 3EMd1ZKSLL7TE8SrUxuxe9d9HLc

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 10
delay-seconds: 0
exclude-code: "404"
https: auto
keyword: flag|password|DB_|define|server-status|phpinfo|Directory listing|Index of
max-body-size: 4096
method: GET
paths: |-
    server-status
    server-info
    phpinfo.php
    info.php
    test.php
    php_info.php
    status
    .well-known/security.txt
    .well-known/openid-configuration
    .well-known/apple-app-site-association
    .well-known/assetlinks.json
    wp-content/uploads/
    wp-content/uploads/2024/
    wp-content/uploads/2025/
    wp-content/uploads/2026/
    wp-content/uploads/listing.php
    wp-content/uploads/index.php
    wp-content/uploads/wp-all-import/
    wp-content/uploads/gravity_forms/
    wp-content/uploads/elementor/
    wp-content/uploads/custom-css-js/
    wp-content/uploads/file-manager/
    wp-content/uploads/sucuri/
    wp-content/uploads/ithemes-security/
    wp-content/uploads/wordfence/
    wp-content/uploads/wp-security-audit-log/
    wp-content/uploads/simple-file-list/
    wp-content/uploads/real-media-library/
    wp-content/uploads/amazon-s3-and-cloudfront/
redirect-times: 0
regexp-match: flag\{|DB_PASSWORD|DB_USER|ServerVersion|phpinfo|Directory listing|Index of|upload|writable
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 29
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/29] server-status -> Status: 403, Size: 317 bytes
[info] === Batch Request Summary ===
[info] Total: 29, Success: 1, Filtered: 28, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-680678777.txt
[info] === Batch HTTP Request Results ===
Total Requests: 29
Successful: 1
Filtered: 28
Errors: 0

--- Request #1 ---
Path: server-status
Status: 403
Size: 317 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Thu, 28 May 2026 18:15:57 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32798</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      server-status                                      403      317       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
