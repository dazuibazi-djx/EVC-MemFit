# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Kuw2UnhLEZNyjkTFGcgEsmPiqI

## Parameters

Parameter generation took **1.16s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:8080/",
    "max-depth": 5,
    "reqs-max": 300,
    "timeout": 10,
    "https-fallback": false
  },
  "call_expectations": "~10s, success when site tree and login/reset endpoints are discovered; failure if connection refused"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: false
max-depth: 5
max-retry: 1
reqs-max: 300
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

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-849650955.txt (size: 493)
``````````

## STDERR

(empty)
