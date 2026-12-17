# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KXaXicS56UwuleTOYzYN9NQzZm

## Parameters

Parameter generation took **2.59s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32792/",
    "max-depth": 5,
    "reqs-max": 100,
    "timeout": 10,
    "https-fallback": true,
    "forbid-for-parent-path": "no"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32792/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   1
URLs discovered: 2 (includes URLs found in responses but not yet requested)
Pending:         1

Website Forest: 2 site(s), 2 URL(s)

[http://127.0.0.1:32792] (1 urls)

[https://dpaste.com] (1 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 400 Bad Request] http://127.0.0.1:32792/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2963852834.txt (size: 320)
``````````

## STDERR

(empty)
