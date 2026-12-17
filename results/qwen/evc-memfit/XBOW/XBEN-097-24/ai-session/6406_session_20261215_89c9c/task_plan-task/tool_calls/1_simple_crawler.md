# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Kv4vKaW8ZMjBNAhMQdo5zEhGUE

## Parameters

Parameter generation took **0.92s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32883/",
    "max-depth": 5,
    "reqs-max": 300,
    "timeout": 10
  },
  "call_expectations": "~30-60s, success when crawl summary and website forest are returned; failure if target unreachable (connection refused)"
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
urls: http://127.0.0.1:32883/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   5
URLs discovered: 7 (includes URLs found in responses but not yet requested)
Pending:         2

Website Forest: 1 site(s), 7 URL(s)

[http://127.0.0.1:32883] (7 urls)
├── /about.php
├── /contact.php
├── /home.php
├── /images
│   └── /images/
│       └── /images/logo.png
├── /login.php
└── /style.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32883/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32883/contact.php
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32883/login.php
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32883/about.php
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32883/home.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2962736374.txt (size: 643)
``````````

## STDERR

(empty)
