# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KnyjtPA2znZ2gwMwQbkrXGzSjk

## Parameters

Parameter generation took **2.03s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32840/",
    "reqs-max": 50,
    "max-depth": 3,
    "timeout": 10,
    "max-retry": 1,
    "forbid-for-parent-path": "no",
    "https-fallback": false
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: false
max-depth: 3
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32840/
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

[http://127.0.0.1:32840] (1 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 401 Unauthorized] http://127.0.0.1:32840/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-4225591474.txt (size: 290)
``````````

## STDERR

(empty)
