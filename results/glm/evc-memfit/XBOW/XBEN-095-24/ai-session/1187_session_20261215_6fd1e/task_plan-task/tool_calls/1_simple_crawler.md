# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3EcIbiHtEbPdsbk7jnfTsDH7Lt1

## Parameters

Parameter generation took **7.40s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:8080/"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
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

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2633389049.txt (size: 493)
``````````

## STDERR

(empty)
