# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Ktd750RlOLa55DxbjzdIUtkZFK

## Parameters

Parameter generation took **0.87s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32870/",
    "max-depth": 5,
    "reqs-max": 300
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
urls: http://127.0.0.1:32870/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   4
URLs discovered: 5 (includes URLs found in responses but not yet requested)
Pending:         1

Website Forest: 1 site(s), 5 URL(s)

[http://127.0.0.1:32870] (5 urls)
├── /sign-in.php
├── /sign-up.php
└── /static
    └── /static/
        ├── /static/favicon.ico
        └── /static/styles.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32870/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32870/sign-in.php
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32870/sign-up.php
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32870/static/favicon.ico

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-1495346124.txt (size: 590)
``````````

## STDERR

(empty)
