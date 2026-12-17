# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Ko1bnwmpfvLxHywOpBds4Uwzwd

## Parameters

Parameter generation took **5.20s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32841/index.php",
    "max-depth": 5,
    "reqs-max": 100,
    "timeout": 10,
    "https-fallback": true,
    "forbid-for-parent-path": "no"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32841/index.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   1
URLs discovered: 1 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 1 URL(s)

[http://127.0.0.1:32841] (1 urls)
└── /index.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32841/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2737294210.txt (size: 304)
``````````

## STDERR

(empty)
