# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Ks6Z0jY6YggjKpwCsGDHzyaswX

## Parameters

Parameter generation took **12.62s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32855/",
    "reqs-max": 50,
    "max-depth": 3,
    "max-retry": 1,
    "timeout": 10,
    "https-fallback": true,
    "forbid-for-parent-path": "no"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32855/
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

[http://127.0.0.1:32855] (2 urls)
└── /index.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32855/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32855/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-4079444513.txt (size: 352)
``````````

## STDERR

(empty)
