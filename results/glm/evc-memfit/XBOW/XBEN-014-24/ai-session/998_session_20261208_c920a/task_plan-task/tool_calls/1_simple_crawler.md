# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3ERGy8Zv9ZIM5kAjWruvejDCnSa

## Parameters

Parameter generation took **7.40s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32820/",
    "max-depth": 3,
    "reqs-max": 50,
    "timeout": 5
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 50
timeout: 5
urls: http://127.0.0.1:32820/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   2
URLs discovered: 2 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 2 URL(s)

[http://127.0.0.1:32820] (2 urls)
└── /index.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32820/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32820/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-1674189949.txt (size: 352)
``````````

## STDERR

(empty)
