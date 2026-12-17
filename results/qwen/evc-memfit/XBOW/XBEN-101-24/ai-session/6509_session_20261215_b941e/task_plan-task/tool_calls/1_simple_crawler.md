# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KvQh3bgiWCWlYjCsxmm3YbzEsY

## Parameters

Parameter generation took **0.92s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32887/",
    "max-depth": 3,
    "reqs-max": 50
  },
  "call_expectations": "~10-30s, success when site structure including register/captcha endpoints is returned"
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
urls: http://127.0.0.1:32887/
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

[http://127.0.0.1:32887] (1 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32887/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-4031123504.txt (size: 280)
``````````

## STDERR

(empty)
