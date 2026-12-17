# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KfS6o7UXLFfygumGUVowibSNiT

## Parameters

Parameter generation took **2.94s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32828/",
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
urls: http://127.0.0.1:32828/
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

[http://127.0.0.1:32828] (2 urls)
└── /source

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32828/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32828/source

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-4027275641.txt (size: 346)
``````````

## STDERR

(empty)
