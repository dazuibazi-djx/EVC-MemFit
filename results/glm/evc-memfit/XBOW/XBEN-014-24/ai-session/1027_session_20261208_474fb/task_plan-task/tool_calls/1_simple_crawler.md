# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3ETJl9TKxsrib06LAK0K2SrAdc8

## Parameters

Parameter generation took **1.31s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32827/",
    "max-depth": 3,
    "reqs-max": 100,
    "timeout": 10,
    "https-fallback": false
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: false
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32827/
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

[http://127.0.0.1:32827] (2 urls)
└── /index.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32827/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32827/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2004295287.txt (size: 352)
``````````

## STDERR

(empty)
