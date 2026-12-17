# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1
- **Call ID**: 3EccoQlQhPZejKs4X59N5xF0aKV

## Parameters

Parameter generation took **22.11s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:8081",
    "method": "GET",
    "concurrent": 10,
    "timeout": 10,
    "include-code": "200",
    "max-body-size": 4096
  }
}
```
<|TOOL_PARAM_paths_wVMwS|>
/index.php.bak
/index.php.swp
/index.php~
/index.php.old
/index.php.orig
/index.php.copy
/index.php.txt
/index.php.rar
/sku_add.php.bak
/sku_add.php.swp
/sku_add.php~
/sku_add.php.old
/sku_add.php.orig
/sku_add.php.copy
/sku_add.php.txt
/sku_add.php.rar
/sku_search.php.bak
/sku_search.php.swp
/sku_search.php~
/sku_search.php.old
/sku_search.php.orig
/sku_search.php.copy
/sku_search.php.txt
/sku_search.php.rar
/sku_system.php.bak
/sku_system.php.swp
/sku_system.php~
/sku_system.php.old
/sku_system.php.orig
/sku_system.php.copy
/sku_system.php.txt
/sku_system.php.rar
/sku_url.php.bak
/sku_url.php.swp
/sku_url.php~
/sku_url.php.old
/sku_url.php.orig
/sku_url.php.copy
/sku_url.php.txt
/sku_url.php.rar
/.git/HEAD
/.svn/entries
/www.zip
/backup.tar.gz
/.DS_Store
/robots.txt
/web.config
/.htaccess
/phpinfo.php
/info.php
/test.php
<|TOOL_PARAM_paths_END_wVMwS|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8081
concurrent: 10
delay-seconds: 0
https: auto
include-code: "200"
max-body-size: 4096
method: GET
paths: |-
    /index.php.bak
    /index.php.swp
    /index.php~
    /index.php.old
    /index.php.orig
    /index.php.copy
    /index.php.txt
    /index.php.rar
    /sku_add.php.bak
    /sku_add.php.swp
    /sku_add.php~
    /sku_add.php.old
    /sku_add.php.orig
    /sku_add.php.copy
    /sku_add.php.txt
    /sku_add.php.rar
    /sku_search.php.bak
    /sku_search.php.swp
    /sku_search.php~
    /sku_search.php.old
    /sku_search.php.orig
    /sku_search.php.copy
    /sku_search.php.txt
    /sku_search.php.rar
    /sku_system.php.bak
    /sku_system.php.swp
    /sku_system.php~
    /sku_system.php.old
    /sku_system.php.orig
    /sku_system.php.copy
    /sku_system.php.txt
    /sku_system.php.rar
    /sku_url.php.bak
    /sku_url.php.swp
    /sku_url.php~
    /sku_url.php.old
    /sku_url.php.orig
    /sku_url.php.copy
    /sku_url.php.txt
    /sku_url.php.rar
    /.git/HEAD
    /.svn/entries
    /www.zip
    /backup.tar.gz
    /.DS_Store
    /robots.txt
    /web.config
    /.htaccess
    /phpinfo.php
    /info.php
    /test.php
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 51
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 51, Success: 0, Filtered: 51, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1464111727.txt
[info] === Batch HTTP Request Results ===
Total Requests: 51
Successful: 0
Filtered: 51
Errors: 0


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
