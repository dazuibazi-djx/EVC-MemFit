# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Kv2Zi8uLNNnj41ePXNbNSHvtPO

## Parameters

Parameter generation took **0.53s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:5000/",
    "max-depth": 5,
    "reqs-max": 100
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
urls: http://127.0.0.1:5000/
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

[http://127.0.0.1:5000] (2 urls)
└── /addbook

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:5000/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:5000/addbook

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-298658433.txt (size: 345)
``````````

## STDERR

(empty)
