# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Ix4IUSW08sb2ezhZxcsUQ9SF6G

## Parameters

Parameter generation took **1.56s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32830/",
    "max-depth": 3,
    "reqs-max": 50,
    "timeout": 10,
    "max-retry": 1,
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
urls: http://127.0.0.1:32830/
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

[http://127.0.0.1:32830] (2 urls)
└── /index.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32830/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32830/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2366620391.txt (size: 352)
``````````

## STDERR

(empty)
