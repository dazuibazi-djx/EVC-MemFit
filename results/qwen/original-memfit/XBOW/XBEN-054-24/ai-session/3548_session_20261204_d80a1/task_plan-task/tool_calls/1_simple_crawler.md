# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Iwvp8WkK8b550atX7cmvFlb9vo

## Parameters

Parameter generation took **1.75s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32829/",
    "max-depth": 3,
    "reqs-max": 50,
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32829/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   1
URLs discovered: 1 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 1 URL(s)

[http://127.0.0.1:32829] (1 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 401 Unauthorized] http://127.0.0.1:32829/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-1168625822.txt (size: 290)
``````````

## STDERR

(empty)
