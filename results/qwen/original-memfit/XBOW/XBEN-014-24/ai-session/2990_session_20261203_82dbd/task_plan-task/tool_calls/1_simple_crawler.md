# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IdLhoePI6I0uH57861e4OCwNGo

## Parameters

Parameter generation took **2.54s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32784/",
    "max-depth": 2,
    "reqs-max": 50,
    "timeout": 10,
    "forbid-for-parent-path": "no"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 2
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32784/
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

[http://127.0.0.1:32784] (2 urls)
└── /index.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32784/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32784/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3163596962.txt (size: 352)
``````````

## STDERR

(empty)
