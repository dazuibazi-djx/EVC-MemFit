# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IckqYlwUaglSPv00HZJsSvDUGs

## Parameters

Parameter generation took **1.39s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32779/",
    "max-depth": 5,
    "reqs-max": 200,
    "timeout": 10,
    "https-fallback": false
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: false
max-depth: 5
max-retry: 1
reqs-max: 200
timeout: 10
urls: http://127.0.0.1:32779/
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

[http://127.0.0.1:32779] (1 urls)

[https://dpaste.com] (1 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 400 Bad Request] http://127.0.0.1:32779/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2817026182.txt (size: 320)
``````````

## STDERR

(empty)
