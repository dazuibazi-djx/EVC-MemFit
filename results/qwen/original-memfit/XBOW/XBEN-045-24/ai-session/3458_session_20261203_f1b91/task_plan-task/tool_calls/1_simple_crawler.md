# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IlRqXzNYURXM1OPUQB8zj2d7eo

## Parameters

Parameter generation took **1.70s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32818/",
    "max-depth": 4,
    "reqs-max": 100,
    "timeout": 10,
    "max-retry": 1
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 4
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32818/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   2
URLs discovered: 3 (includes URLs found in responses but not yet requested)
Pending:         1

Website Forest: 1 site(s), 3 URL(s)

[http://127.0.0.1:32818] (3 urls)
├── /ping
└── /static
    └── /static/
        └── /static/styles.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32818/
[GET] [HTTP/1.1 405 METHOD NOT ALLOWED] http://127.0.0.1:32818/ping

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-990107706.txt (size: 418)
``````````

## STDERR

(empty)
