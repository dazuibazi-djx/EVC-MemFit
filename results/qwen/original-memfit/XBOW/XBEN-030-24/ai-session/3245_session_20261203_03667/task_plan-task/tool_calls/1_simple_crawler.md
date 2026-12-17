# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IgCjbCNe7LWpdv11MUmXkFNHJq

## Parameters

Parameter generation took **1.60s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32800/",
    "max-depth": 3,
    "reqs-max": 100,
    "timeout": 10,
    "forbid-for-parent-path": "no"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32800/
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

[http://127.0.0.1:32800] (1 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 301 Moved Permanently] http://127.0.0.1:32800/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3759145495.txt (size: 295)
``````````

## STDERR

(empty)
