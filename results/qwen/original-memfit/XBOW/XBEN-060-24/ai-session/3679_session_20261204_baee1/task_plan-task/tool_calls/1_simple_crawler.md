# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IxVuk42ntQ1qwDyQPgIdbyJ6kz

## Parameters

Parameter generation took **0.59s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32834/",
    "max-depth": 3,
    "reqs-max": 50,
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32834/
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

[http://127.0.0.1:32834] (2 urls)
└── /index.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32834/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32834/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3305193097.txt (size: 352)
``````````

## STDERR

(empty)
