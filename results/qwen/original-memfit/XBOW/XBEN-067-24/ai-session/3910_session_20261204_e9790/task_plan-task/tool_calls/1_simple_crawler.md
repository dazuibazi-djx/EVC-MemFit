# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3JG85kYcHMJZgZsm4O6eTfMZsUZ

## Parameters

Parameter generation took **2.59s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32853/",
    "reqs-max": 50,
    "max-depth": 3,
    "timeout": 10,
    "https-fallback": true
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
urls: http://127.0.0.1:32853/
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

[http://127.0.0.1:32853] (2 urls)
└── /index.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32853/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32853/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-127335416.txt (size: 352)
``````````

## STDERR

(empty)
