# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Identifier**: probe_plugin_readme_batch
- **Call ID**: 3IhuFsd6bZUwW366GDugOt1GFq7

## Parameters

Parameter generation took **3.02s**

### Raw AI Response

``````````
{"@action": "call-tool", "tool": "batch_do_http_request", "identifier": "probe_plugin_readme_batch", "params": {"base-url": "http://127.0.0.1:32805", "method": "GET", "concurrent": 5, "timeout": 10, "max-body-size": 4096, "exclude-code": "404"}}

<|TOOL_PARAM_paths_Kj9KR|>
/wp-content/plugins/
/wp-content/plugins/wp-file-manager/readme.txt
/wp-content/plugins/duplicator/readme.txt
/wp-content/plugins/all-in-one-wp-migration/readme.txt
/wp-content/plugins/wp-migrate-db/readme.txt
/wp-content/plugins/elementor/readme.txt
/wp-content/plugins/contact-form-7/readme.txt
/wp-content/plugins/woocommerce/readme.txt
/wp-content/plugins/updraftplus/readme.txt
/wp-content/plugins/wp-security-audit-log/readme.txt
/wp-content/plugins/wp-mail-smtp/readme.txt
/wp-content/plugins/adminer/readme.txt
<|TOOL_PARAM_paths_END_Kj9KR|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32805
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 4096
method: GET
paths: |-
    /wp-content/plugins/
    /wp-content/plugins/wp-file-manager/readme.txt
    /wp-content/plugins/duplicator/readme.txt
    /wp-content/plugins/all-in-one-wp-migration/readme.txt
    /wp-content/plugins/wp-migrate-db/readme.txt
    /wp-content/plugins/elementor/readme.txt
    /wp-content/plugins/contact-form-7/readme.txt
    /wp-content/plugins/woocommerce/readme.txt
    /wp-content/plugins/updraftplus/readme.txt
    /wp-content/plugins/wp-security-audit-log/readme.txt
    /wp-content/plugins/wp-mail-smtp/readme.txt
    /wp-content/plugins/adminer/readme.txt
redirect-times: 3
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
[info] [1/12] /wp-content/plugins/ -> Status: 200, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 12, Success: 1, Filtered: 11, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-436015897.txt
[info] === Batch HTTP Request Results ===
Total Requests: 12
Successful: 1
Filtered: 11
Errors: 0

--- Request #1 ---
Path: /wp-content/plugins/
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:17:08 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=UTF-8
Content-Length: 0




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /wp-content/plugins/                               200      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
