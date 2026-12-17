# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IgRzSmqXLPM3sk0IdrqFvCgX47

## Parameters

Parameter generation took **1.60s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32803/",
    "max-depth": 5,
    "reqs-max": 100,
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32803/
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

[http://127.0.0.1:32803] (3 urls)
├── /convert
└── /static
    └── /static/
        └── /static/style.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32803/
[GET] [HTTP/1.1 405 METHOD NOT ALLOWED] http://127.0.0.1:32803/convert

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-208935022.txt (size: 423)
``````````

## STDERR

(empty)
