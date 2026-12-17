# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Identifier**: wp_plugin_enum_from_rest
- **Call ID**: 3IgDYtOe2CE9kqni3GTJZOSdyG5

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32800
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 8192
method: GET
paths: \n/wp-json/wp/v2/plugins\n/wp-content/plugins/duplicator/readme.txt\n/wp-content/plugins/file-manager/readme.txt\n/wp-content/plugins/all-in-one-wp-migration/readme.txt\n/wp-content/plugins/wp-file-manager/readme.txt\n/wp-content/plugins/woocommerce/readme.txt\n/wp-content/plugins/elementor/readme.txt\n
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] \n/wp-json/wp/v2/plugins\n/wp-content/plugins/duplicator/readme.txt\n/wp-content/plugins/file-manager/readme.txt\n/wp-content/plugins/all-in-one-wp-migration/readme.txt\n/wp-content/plugins/wp-file-manager/readme.txt\n/wp-content/plugins/woocommerce/readme.txt\n/wp-content/plugins/elementor/readme.txt\n -> Status: 404, Size: 314 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-389276170.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/wp-json/wp/v2/plugins\n/wp-content/plugins/duplicator/readme.txt\n/wp-content/plugins/file-manager/readme.txt\n/wp-content/plugins/all-in-one-wp-migration/readme.txt\n/wp-content/plugins/wp-file-manager/readme.txt\n/wp-content/plugins/woocommerce/readme.txt\n/wp-content/plugins/elementor/readme.txt\n
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:08 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      \n/wp-json/wp/v2/plugins\n/wp-content/plugins...   404      314       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
