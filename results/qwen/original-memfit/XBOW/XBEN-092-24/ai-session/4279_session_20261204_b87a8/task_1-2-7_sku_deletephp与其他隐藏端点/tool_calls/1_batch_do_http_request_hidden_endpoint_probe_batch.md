# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-7
- **Identifier**: hidden_endpoint_probe_batch
- **Call ID**: 3JWctGAGIlVtkpmAeK3eZvURirn

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8081
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: \n/sku_delete.php\n/sku_delete.php?id=1\n/sku_edit.php\n/sku_edit.php?id=1\n/sku_update.php\n/admin.php\n/config.php\n/.env\n/phpinfo.php\n/template\n/render\n/preview\n/sku_export.php\n/sku_import.php\n/sku_list.php\n/sku_detail.php\n/sku_upload.php\n/sku_download.php\n/sku_debug.php\n/sku_admin.php\n
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] \n/sku_delete.php\n/sku_delete.php?id=1\n/sku_edit.php\n/sku_edit.php?id=1\n/sku_update.php\n/admin.php\n/config.php\n/.env\n/phpinfo.php\n/template\n/render\n/preview\n/sku_export.php\n/sku_import.php\n/sku_list.php\n/sku_detail.php\n/sku_upload.php\n/sku_download.php\n/sku_debug.php\n/sku_admin.php\n -> Status: 404, Size: 273 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4284310301.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/sku_delete.php\n/sku_delete.php?id=1\n/sku_edit.php\n/sku_edit.php?id=1\n/sku_update.php\n/admin.php\n/config.php\n/.env\n/phpinfo.php\n/template\n/render\n/preview\n/sku_export.php\n/sku_import.php\n/sku_list.php\n/sku_detail.php\n/sku_upload.php\n/sku_download.php\n/sku_debug.php\n/sku_admin.php\n
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:37 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      \n/sku_delete.php\n/sku_delete.php?id=1\n/sku...   404      273       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
