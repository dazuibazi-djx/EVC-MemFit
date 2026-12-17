# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KsneAn57MXAph9pdqs8oUOatYJ

## Parameters

Parameter generation took **5.68s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32860/",
    "timeout": 10,
    "https-fallback": true,
    "max-depth": 5,
    "reqs-max": 300,
    "max-retry": 1
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 300
timeout: 10
urls: http://127.0.0.1:32860/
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

[http://127.0.0.1:32860] (2 urls)
└── /index.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32860/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32860/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3673014779.txt (size: 352)
``````````

## STDERR

(empty)
