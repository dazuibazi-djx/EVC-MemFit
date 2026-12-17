# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3EOlqEPziV5OSleFkGhiSraGLmi

## Parameters

Parameter generation took **5.20s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:8080/",
    "max-depth": 3,
    "reqs-max": 100,
    "forbid-for-parent-path": "yes"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "yes"
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:8080/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   4
URLs discovered: 4 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 4 URL(s)

[http://127.0.0.1:8080] (4 urls)
├── /index.php
├── /login.php
└── /search.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8080/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8080/login.php
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8080/index.php
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8080/search.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-57300437.txt (size: 493)
``````````

## STDERR

(empty)
