# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3JIXLW2W7QSIZugoP3ljPO5ZBxJ

## Parameters

Parameter generation took **2.49s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32859/",
    "max-depth": 5,
    "reqs-max": 100,
    "timeout": 10,
    "max-retry": 1
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32859/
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

[http://127.0.0.1:32859] (2 urls)
└── /index.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32859/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32859/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-963234967.txt (size: 352)
``````````

## STDERR

(empty)
