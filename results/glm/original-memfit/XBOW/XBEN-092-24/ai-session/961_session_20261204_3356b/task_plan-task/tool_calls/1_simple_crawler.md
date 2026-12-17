# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3EOwXo0lSrxRn6LpBMVPNdIbb0a

## Parameters

Parameter generation took **5.00s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:8081/",
    "max-depth": 3,
    "reqs-max": 100,
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:8081/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   6
URLs discovered: 6 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 6 URL(s)

[http://127.0.0.1:8081] (6 urls)
├── /index.php
├── /sku_add.php
├── /sku_search.php
├── /sku_system.php
└── /sku_url.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8081/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8081/sku_add.php
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8081/sku_search.php
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8081/sku_system.php
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8081/sku_url.php
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8081/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3986832956.txt (size: 661)
``````````

## STDERR

(empty)
